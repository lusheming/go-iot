package ports

import "context"

type Message struct {
	DeviceID string
	Topic    string
	Payload  []byte
	QoS      int
	Meta     map[string]string
}

type MessageHandler func(Message)

type MessageBus interface {
	Publish(ctx context.Context, topic string, msg Message) error
	Subscribe(ctx context.Context, topic string, handler MessageHandler) (unsubscribe func(), err error)
}
