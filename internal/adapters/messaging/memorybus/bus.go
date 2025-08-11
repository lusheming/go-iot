package memorybus

import (
	"context"
	"sync"

	"go-iot/internal/ports"
)

type subscriber struct {
	ctx     context.Context
	handler ports.MessageHandler
}

type Bus struct {
	mu     sync.RWMutex
	topics map[string][]*subscriber
}

func New() *Bus {
	return &Bus{topics: make(map[string][]*subscriber)}
}

func (b *Bus) Publish(ctx context.Context, topic string, msg ports.Message) error {
	b.mu.RLock()
	subs := b.topics[topic]
	b.mu.RUnlock()
	for _, s := range subs {
		select {
		case <-s.ctx.Done():
			// skip
		default:
			go s.handler(msg)
		}
	}
	return nil
}

func (b *Bus) Subscribe(ctx context.Context, topic string, handler ports.MessageHandler) (func(), error) {
	s := &subscriber{ctx: ctx, handler: handler}
	b.mu.Lock()
	b.topics[topic] = append(b.topics[topic], s)
	b.mu.Unlock()
	return func() {
		b.mu.Lock()
		subs := b.topics[topic]
		for i, sub := range subs {
			if sub == s {
				b.topics[topic] = append(subs[:i], subs[i+1:]...)
				break
			}
		}
		b.mu.Unlock()
	}, nil
}
