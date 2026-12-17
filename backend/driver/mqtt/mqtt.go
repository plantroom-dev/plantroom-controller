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
	"sync"
	"time"

	"plantroom-controller/engine"
	"plantroom-controller/engine/component"

	paho "github.com/eclipse/paho.mqtt.golang"
	"github.com/eclipse/paho.mqtt.golang/packets"
)

func Start(ctx context.Context, runner *engine.Runner) {
	connections := map[string]*connection{}
	snapshot, _ := runner.Subscribe(func(changes map[string]any) {
		for _, conn := range connections {
			conn.handleChanges(changes)
		}
	})

	for _, comp := range snapshot {
		if comp.Type != component.MqttConnectionType {
			continue
		}

		conn := &connection{
			id:     comp.Id,
			inputs: map[string]*input{},
			runner: runner,
			notify: make(chan struct{}, 1),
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
		switch comp.Type {
		case component.MqttInputType:
			input := &input{id: comp.Id}
			var connectionName string
			for _, p := range comp.Properties {
				switch p.Schema {
				case component.MqttInputConnection:
					connectionName, _ = p.Value.(string)
				case component.MqttInputTopic:
					input.topic, _ = p.Value.(string)
				case component.MqttInputFields:
					input.fields, _ = p.Value.([]component.MqttField)
				}
			}

			conn := connections[connectionName]
			conn.inputs[input.topic] = input
		case component.MqttOutputType:
			output := &output{id: comp.Id, values: map[string]any{}}
			var connectionName string
			for _, p := range comp.Properties {
				switch p.Schema {
				case component.MqttOutputConnection:
					connectionName, _ = p.Value.(string)
				case component.MqttOutputTopic:
					output.topic, _ = p.Value.(string)
				case component.MqttOutputFields:
					output.fields, _ = p.Value.([]component.MqttField)
				case component.MqttOutputQos:
					qos, _ := p.Value.(int)
					output.qos = byte(max(0, min(qos, 2)))
				case component.MqttOutputRetain:
					output.retain, _ = p.Value.(bool)
				}
			}

			for _, p := range comp.Properties {
				for _, field := range output.fields {
					if p.Schema.Name == field.Name && p.Value != nil {
						output.values[field.Path] = p.Value
					}
				}
			}

			conn := connections[connectionName]
			conn.outputs = append(conn.outputs, output)
		}
	}

	for _, conn := range connections {
		go conn.run(ctx)
	}
}

type input struct {
	id     string
	topic  string
	fields []component.MqttField
}

type output struct {
	id     string
	topic  string
	fields []component.MqttField
	qos    byte
	retain bool
	values map[string]any
	dirty  bool
}

type connection struct {
	id                string
	address           string
	port              int
	username          string
	password          string
	reconnectInterval time.Duration
	inputs            map[string]*input
	runner            *engine.Runner

	mu      sync.Mutex
	outputs []*output
	notify  chan struct{}
}

func (c *connection) connect(ctx context.Context, lost chan<- error) (paho.Client, error) {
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
	for _, input := range c.inputs {
		filters[input.topic] = 0
	}

	if len(filters) == 0 {
		return client, nil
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

func (c *connection) messageHandler(client paho.Client, message paho.Message) {
	input, ok := c.inputs[message.Topic()]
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
	for _, field := range input.fields {
		values[input.id+"."+field.Name] = parsed[field.Path]
	}

	c.runner.Submit(values)
}

func (c *connection) run(ctx context.Context) {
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
		c.publish(ctx, client, true)
		for connected := true; connected; {
			select {
			case <-ctx.Done():
				client.Disconnect(0)
				return
			case <-c.notify:
				c.publish(ctx, client, false)
			case err := <-lost:
				// We don't need to update the status here, we will immediately transition to "Connecting"
				log.Printf("MQTT connection lost: %v\n", err)
				connected = false
			}
		}
	}
}

func (c *connection) handleChanges(changes map[string]any) {
	c.mu.Lock()
	defer c.mu.Unlock()

	changed := false
	for _, output := range c.outputs {
		for _, field := range output.fields {
			value, ok := changes[output.id+"."+field.Name]
			if !ok {
				continue
			}

			changed = true
			output.dirty = true
			if value == nil {
				delete(output.values, field.Path)
			} else {
				output.values[field.Path] = value
			}
		}
	}

	if changed {
		select {
		case c.notify <- struct{}{}:
		default: // A signal is already pending.
		}
	}
}

func (c *connection) publish(ctx context.Context, client paho.Client, all bool) {
	type message struct {
		id      string
		topic   string
		qos     byte
		retain  bool
		payload []byte
	}

	c.mu.Lock()
	messages := []message{}
	for _, output := range c.outputs {
		if !all && !output.dirty {
			continue
		}

		output.dirty = false
		payload, err := json.Marshal(output.values)
		if err != nil {
			log.Printf("MqttOutput %s: serialization failed: %v\n", output.id, err)
			continue
		}

		messages = append(messages, message{output.id, output.topic, output.qos, output.retain, payload})
	}

	c.mu.Unlock()
	for _, m := range messages {
		token := client.Publish(m.topic, m.qos, m.retain, m.payload)
		select {
		case <-ctx.Done():
			return
		case <-token.Done():
			if err := token.Error(); err != nil {
				log.Printf("MqttOutput %s: publishing to %s failed: %v\n", m.id, m.topic, err)
			}
		}
	}
}
