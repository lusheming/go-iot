package coapserver

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"time"

	"github.com/plgd-dev/go-coap/v2/message"
	"github.com/plgd-dev/go-coap/v2/message/codes"
	"github.com/plgd-dev/go-coap/v2/mux"
	coapnet "github.com/plgd-dev/go-coap/v2/net"
	"github.com/plgd-dev/go-coap/v2/udp"

	"go-iot/internal/app/ingress"
	"go-iot/internal/platform/config"
	"go-iot/internal/platform/logger"
)

type Server struct {
	log *logger.Logger
	cfg config.Config
	ing *ingress.Service
	srv *udp.Server
}

func New(log *logger.Logger, cfg config.Config, ing *ingress.Service) *Server {
	return &Server{log: log, cfg: cfg, ing: ing}
}

func (s *Server) Start() error {
	r := mux.NewRouter()
	r.Handle("/ingest", mux.HandlerFunc(s.handleIngest))
	l, err := coapnet.NewListenUDP("udp", s.cfg.CoAPAddr)
	if err != nil {
		return err
	}
	s.srv = udp.NewServer(udp.WithMux(r))
	go func() {
		if err := s.srv.Serve(l); err != nil {
			s.log.Error("coap server stopped", logger.Fields{"err": err})
		}
	}()
	s.log.Info("coap listening", logger.Fields{"addr": s.cfg.CoAPAddr})
	return nil
}

func (s *Server) Stop(ctx context.Context) error {
	_ = ctx
	s.srv.Stop()
	time.Sleep(100 * time.Millisecond)
	return nil
}

type coapIngest struct {
	DeviceID string          `json:"deviceId"`
	Payload  json.RawMessage `json:"payload"`
	Topic    string          `json:"topic"`
}

func (s *Server) handleIngest(w mux.ResponseWriter, r *mux.Message) {
	var req coapIngest
	data, _ := io.ReadAll(r.Body)
	if err := json.Unmarshal(data, &req); err != nil {
		_ = w.SetResponse(codes.BadRequest, message.TextPlain, bytes.NewReader(nil))
		return
	}
	_ = s.ing.Ingest(context.Background(), ingress.Message{DeviceID: req.DeviceID, Topic: req.Topic, Payload: []byte(req.Payload), QoS: 0})
	_ = w.SetResponse(codes.Content, message.AppJSON, bytes.NewReader(nil))
}
