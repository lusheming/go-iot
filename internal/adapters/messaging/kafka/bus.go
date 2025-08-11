package kafka

import (
	"context"
	"sync"

	kafka "github.com/segmentio/kafka-go"

	"go-iot/internal/ports"
)

// Bus 是基于 segmentio/kafka-go 的简易封装。
// - Publish 使用 Hash balancer，按 deviceId 键路由，保障同一设备有序。
// - Subscribe 基于 Group 订阅单个 topic；多 topic 可通过外层循环多次订阅实现。
// 在生产环境中建议将 Reader/Writer 复用与池化、并提供关闭生命周期管理。

type Bus struct {
	brokers []string
	group   string
	writers sync.Map // topic -> *kafka.Writer
}

func New(brokers []string, group string) *Bus {
	return &Bus{brokers: brokers, group: group}
}

func (b *Bus) getWriter(topic string) *kafka.Writer {
	if v, ok := b.writers.Load(topic); ok {
		return v.(*kafka.Writer)
	}
	w := &kafka.Writer{
		Addr:     kafka.TCP(b.brokers...),
		Topic:    topic,
		Balancer: &kafka.Hash{},
	}
	actual, _ := b.writers.LoadOrStore(topic, w)
	return actual.(*kafka.Writer)
}

func (b *Bus) Publish(ctx context.Context, topic string, msg ports.Message) error {
	w := b.getWriter(topic)
	return w.WriteMessages(ctx, kafka.Message{
		Key:   []byte(msg.DeviceID),
		Value: msg.Payload,
	})
}

func (b *Bus) Subscribe(ctx context.Context, topic string, handler ports.MessageHandler) (func(), error) {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers: b.brokers,
		Topic:   topic,
		GroupID: b.group,
	})
	go func() {
		defer r.Close()
		for {
			m, err := r.ReadMessage(ctx)
			if err != nil {
				return
			}
			handler(ports.Message{
				DeviceID: string(m.Key),
				Topic:    topic,
				Payload:  m.Value,
				QoS:      1,
			})
		}
	}()
	return func() { _ = r.Close() }, nil
}

// SubscribeMulti 提供一个简单的多 topic 订阅演示：
// 调用方可并行调用 Subscribe 以避免单 reader 局限，也可按需扩展为正则匹配扫描创建 reader。
func (b *Bus) SubscribeMulti(ctx context.Context, topics []string, handler ports.MessageHandler) (func(), error) {
	unsubs := make([]func(), 0, len(topics))
	for _, t := range topics {
		u, err := b.Subscribe(ctx, t, handler)
		if err != nil {
			return nil, err
		}
		unsubs = append(unsubs, u)
	}
	return func() {
		for _, u := range unsubs {
			u()
		}
	}, nil
}
