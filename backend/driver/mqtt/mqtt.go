package mqtt

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"log"
	"net"
	"net/url"
	"strconv"
	"time"

	"plantroom-controller/engine"
	"plantroom-controller/engine/component"

	paho "github.com/eclipse/paho.mqtt.golang"
	"github.com/eclipse/paho.mqtt.golang/packets"
)

func Start(ctx context.Context, runner *engine.Runner) {
	snapshot := runner.Snapshot()

	connections := map[string]connection{}
	for _, comp := range snapshot {
		if comp.Type != component.MqttConnectionType {
			continue
		}

		conn := connection{
			id:        comp.Id,
			listeners: map[string]listener{},
			runner:    runner,
		}
		for _, p := range comp.Properties {
			switch p.Schema {
			case component.MqttAddress:
				conn.address, _ = p.Value.(string)
			case component.MqttPort:
				conn.port, _ = p.Value.(int)
			case component.MqttUsername:
				conn.username, _ = p.Value.(string)
			case component.MqttPassword:
				conn.password, _ = p.Value.(string)
			case component.MqttReconnectInterval:
				reconnectInterval, _ := p.Value.(int)
				if reconnectInterval < 1000 {
					reconnectInterval = 1000
				}

				conn.reconnectInterval = time.Duration(reconnectInterval) * time.Millisecond
			}
		}

		connections[comp.Id] = conn
	}

	for _, comp := range snapshot {
		if comp.Type != component.MqttListenerType {
			continue
		}

		listener := listener{id: comp.Id}
		var connectionName string
		for _, p := range comp.Properties {
			switch p.Schema {
			case component.MqttListenerConnection:
				connectionName, _ = p.Value.(string)
			case component.MqttListenerTopic:
				listener.topic, _ = p.Value.(string)
			case component.MqttListenerFields:
				listener.fields, _ = p.Value.([]component.MqttListenerField)
			}
		}

		connections[connectionName].listeners[listener.topic] = listener
	}

	for _, conn := range connections {
		go conn.run(ctx)
	}
}

type listener struct {
	id     string
	topic  string
	fields []component.MqttListenerField
}

type connection struct {
	id                string
	address           string
	port              int
	username          string
	password          string
	reconnectInterval time.Duration
	listeners         map[string]listener
	runner            *engine.Runner
}

func (c connection) connect(ctx context.Context, lost chan<- error) (paho.Client, error) {
	opts := paho.NewClientOptions()
	opts.Servers = []*url.URL{{Scheme: "tcp", Host: net.JoinHostPort(c.address, strconv.Itoa(c.port))}}
	opts.SetClientID("plantroom-controller-" + rand.Text())
	opts.SetUsername(c.username)
	opts.SetPassword(c.password)
	opts.SetAutoReconnect(false)
	opts.SetConnectTimeout(c.reconnectInterval)
	opts.SetConnectionLostHandler(func(_ paho.Client, err error) { lost <- err })
	opts.SetDefaultPublishHandler(c.messageHandler)

	client := paho.NewClient(opts)

	token := client.Connect()
	select {
	case <-ctx.Done():
		client.Disconnect(0)
		return nil, ctx.Err()
	case <-token.Done():
		if err := token.Error(); err != nil {
			client.Disconnect(0)
			return nil, err
		}
	}

	filters := map[string]byte{}
	for _, listener := range c.listeners {
		filters[listener.topic] = 0
	}

	token = client.SubscribeMultiple(filters, nil)
	select {
	case <-ctx.Done():
		client.Disconnect(0)
		return nil, ctx.Err()
	case <-token.Done():
		if err := token.Error(); err != nil {
			client.Disconnect(0)
			return nil, err
		}
	}

	return client, nil
}

func (c connection) messageHandler(client paho.Client, message paho.Message) {
	listener, ok := c.listeners[message.Topic()]
	if !ok {
		return
	}

	var parsed map[string]any
	err := json.Unmarshal(message.Payload(), &parsed)
	if err != nil {
		log.Printf("Invalid JSON arrived: %v", err)
		return
	}

	values := map[string]any{}
	for _, field := range listener.fields {
		values[listener.id+"."+field.Name] = parsed[field.Path]
	}

	c.runner.Submit(values)
}

func (c connection) run(ctx context.Context) {
	lastStatus := "Disconnected"
	lastMqttError := any(nil)
	update := func(status string, reason any) {
		input := map[string]any{}
		if status != lastStatus {
			input[c.id+"."+component.MqttStatus.Name] = status
			lastStatus = status
		}

		if reason != lastMqttError {
			input[c.id+"."+component.MqttError.Name] = reason
			lastMqttError = reason
		}

		c.runner.Submit(input)
	}

	for {
		update(component.MqttStatusConnecting, lastMqttError)
		lost := make(chan error, 1)
		client, err := c.connect(ctx, lost)
		if ctx.Err() != nil {
			return
		}

		if err != nil {
			log.Printf("MQTT connection failed: %v\n", err)
			mqttError := component.MqttErrorUnknown
			if errors.Is(err, packets.ErrorNetworkError) {
				mqttError = component.MqttErrorNetwork
			} else if errors.Is(err, packets.ErrorRefusedBadUsernameOrPassword) {
				mqttError = component.MqttErrorAuthentication
			} else if errors.Is(err, packets.ErrorRefusedNotAuthorised) {
				mqttError = component.MqttErrorAuthorization
			}

			update(component.MqttStatusDisconnected, mqttError)
			select {
			case <-ctx.Done():
				return
			case <-time.After(c.reconnectInterval):
				continue
			}
		}

		update(component.MqttStatusConnected, nil)
		select {
		case <-ctx.Done():
			client.Disconnect(0)
			return
		case err := <-lost:
			// We don't need to update the status here, we will immediately transition to "Connecting"
			log.Printf("MQTT connection lost: %v\n", err)
		}
	}
}
