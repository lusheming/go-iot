package redis

import (
	"context"
	"encoding/json"
	"fmt"

	"go-iot/internal/ports"

	"github.com/redis/go-redis/v9"
)

type Store struct {
	rdb       *redis.Client
	keyPrefix string
}

func New(addr string) *Store {
	if addr == "" {
		addr = "127.0.0.1:6379"
	}
	return &Store{rdb: redis.NewClient(&redis.Options{Addr: addr}), keyPrefix: "shadow:"}
}

func (s *Store) key(id string) string { return s.keyPrefix + id }

func (s *Store) Get(ctx context.Context, deviceID string) (ports.DeviceShadow, error) {
	b, err := s.rdb.Get(ctx, s.key(deviceID)).Bytes()
	if err == redis.Nil {
		return ports.DeviceShadow{DeviceID: deviceID}, nil
	}
	if err != nil {
		return ports.DeviceShadow{}, err
	}
	var sh ports.DeviceShadow
	if err := json.Unmarshal(b, &sh); err != nil {
		return ports.DeviceShadow{}, err
	}
	return sh, nil
}

func (s *Store) save(ctx context.Context, sh ports.DeviceShadow) error {
	b, _ := json.Marshal(sh)
	return s.rdb.Set(ctx, s.key(sh.DeviceID), b, 0).Err()
}

func (s *Store) UpdateReported(ctx context.Context, deviceID string, reported map[string]any) (ports.DeviceShadow, error) {
	sh, err := s.Get(ctx, deviceID)
	if err != nil {
		return ports.DeviceShadow{}, err
	}
	if sh.Reported == nil {
		sh.Reported = map[string]any{}
	}
	for k, v := range reported {
		sh.Reported[k] = v
	}
	sh.Version++
	return sh, s.save(ctx, sh)
}

func (s *Store) UpdateDesired(ctx context.Context, deviceID string, desired map[string]any) (ports.DeviceShadow, error) {
	sh, err := s.Get(ctx, deviceID)
	if err != nil {
		return ports.DeviceShadow{}, err
	}
	if sh.Desired == nil {
		sh.Desired = map[string]any{}
	}
	for k, v := range desired {
		sh.Desired[k] = v
	}
	sh.Version++
	return sh, s.save(ctx, sh)
}

var _ ports.DeviceShadowStore = (*Store)(nil)

func (s *Store) String() string { return fmt.Sprintf("redis shadow(%s)", s.rdb.Options().Addr) }
