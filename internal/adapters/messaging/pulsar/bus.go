//go:build pulsar
// +build pulsar

package pulsarbus

import (
	"context"
	"sync"

	"go-iot/internal/ports"

	pulsar "github.com/apache/pulsar-client-go/pulsar"
)

type Bus struct {
	client       pulsar.Client
	producers    sync.Map // topic -> pulsar.Producer
	subscription string
}

func New(url, subscription string) (*Bus, error) {
	c, err := pulsar.NewClient(pulsar.ClientOptions{URL: url})
	if err != nil {
		return nil, err
	}
	return &Bus{client: c, subscription: subscription}, nil
}

func (b *Bus) getProducer(topic string) (pulsar.Producer, error) {
	if v, ok := b.producers.Load(topic); ok {
		return v.(pulsar.Producer), nil
	}
	p, err := b.client.CreateProducer(pulsar.ProducerOptions{Topic: topic})
	if err != nil {
		return nil, err
	}
	actual, _ := b.producers.LoadOrStore(topic, p)
	return actual.(pulsar.Producer), nil
}

func (b *Bus) Publish(ctx context.Context, topic string, msg ports.Message) error {
	p, err := b.getProducer(topic)
	if err != nil {
		return err
	}
	_, err = p.Send(ctx, &pulsar.ProducerMessage{Key: msg.DeviceID, Payload: msg.Payload})
	return err
}

func (b *Bus) Subscribe(ctx context.Context, topic string, handler ports.MessageHandler) (func(), error) {
	c, err := b.client.Subscribe(pulsar.ConsumerOptions{Topic: topic, SubscriptionName: b.subscription, Type: pulsar.Shared})
	if err != nil {
		return nil, err
	}
	go func() {
		defer c.Close()
		for {
			msg, err := c.Receive(ctx)
			if err != nil {
				return
			}
			handler(ports.Message{DeviceID: msg.Key(), Topic: topic, Payload: msg.Payload(), QoS: 1})
			c.Ack(msg)
		}
	}()
	return func() { _ = c.Close() }, nil
}
