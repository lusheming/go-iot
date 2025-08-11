package mqttserver

import (
	"context"
	"time"

	mqtt "github.com/mochi-co/mqtt/server"
	"github.com/mochi-co/mqtt/server/events"
	"github.com/mochi-co/mqtt/server/listeners"
	"github.com/mochi-co/mqtt/server/listeners/auth"

	"go-iot/internal/app/ingress"
	"go-iot/internal/platform/config"
	"go-iot/internal/platform/logger"
)

type Server struct {
	log    *logger.Logger
	cfg    config.Config
	ing    *ingress.Service
	broker *mqtt.Server
}

func New(log *logger.Logger, cfg config.Config, ing *ingress.Service) *Server {
	return &Server{log: log, cfg: cfg, ing: ing}
}

func (s *Server) Start() error {
	s.broker = mqtt.NewServer(nil)

	tcp := listeners.NewTCP("tcp", s.cfg.MQTTAddr)
	if err := s.broker.AddListener(tcp, &listeners.Config{Auth: new(auth.Allow)}); err != nil {
		return err
	}

	// 上行消息处理：转发到 Ingress
	s.broker.Events.OnMessage = func(cl events.Client, pk events.Packet) (events.Packet, error) {
		deviceID := cl.ID
		if deviceID == "" {
			deviceID = pk.TopicName
		}
		_ = s.ing.Ingest(context.Background(), ingress.Message{
			DeviceID: deviceID,
			Topic:    s.cfg.IngestTopic,
			Payload:  pk.Payload,
			QoS:      0,
		})
		return pk, nil
	}

	go func() {
		if err := s.broker.Serve(); err != nil {
			s.log.Error("mqtt broker stopped", logger.Fields{"err": err})
		}
	}()

	s.log.Info("mqtt listening", logger.Fields{"addr": s.cfg.MQTTAddr})
	return nil
}

func (s *Server) Stop(ctx context.Context) error {
	done := make(chan struct{})
	go func() {
		_ = s.broker.Close()
		close(done)
	}()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(5 * time.Second):
		return context.DeadlineExceeded
	}
}
