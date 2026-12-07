package mqtt

import (
	"context"
	"crypto/rand"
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
	for _, comp := range runner.Snapshot() {
		if comp.Type != component.MqttConnectionType {
			continue
		}

		var conn connection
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

		go conn.run(ctx, runner, comp.Id)
	}
}

type connection struct {
	address           string
	port              int
	username          string
	password          string
	reconnectInterval time.Duration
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

	client := paho.NewClient(opts)

	token := client.Connect()
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-token.Done():
		if err := token.Error(); err != nil {
			return nil, err
		}

		return client, nil
	}
}

func (c connection) run(ctx context.Context, runner *engine.Runner, id string) {
	lastStatus := "Disconnected"
	lastMqttError := any(nil)
	update := func(status string, reason any) {
		input := map[string]any{}
		if status != lastStatus {
			input[id+"."+component.MqttStatus.Name] = status
			lastStatus = status
		}

		if reason != lastMqttError {
			input[id+"."+component.MqttError.Name] = reason
			lastMqttError = reason
		}

		runner.Submit(input)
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
