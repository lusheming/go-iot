//go:build lwm2m
// +build lwm2m

package lwm2mserver

import (
	"context"
	"strings"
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

// 该适配器演示性支持 LwM2M 风格的路径：/{object}/{instance}/{resource}
// 租户鉴权（简化）：从 Query `tenant` 读取并透传到 Meta。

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
	r.DefaultHandle(mux.HandlerFunc(s.handle))
	l, err := coapnet.NewListenUDP("udp", s.cfg.LwM2MAddr)
	if err != nil {
		return err
	}
	s.srv = udp.NewServer(udp.WithMux(r))
	go func() {
		if err := s.srv.Serve(l); err != nil {
			s.log.Error("lwm2m server stopped", logger.Fields{"err": err})
		}
	}()
	s.log.Info("lwm2m listening", logger.Fields{"addr": s.cfg.LwM2MAddr})
	return nil
}

func (s *Server) Stop(ctx context.Context) error {
	_ = ctx
	s.srv.Stop()
	time.Sleep(100 * time.Millisecond)
	return nil
}

func (s *Server) handle(w mux.ResponseWriter, r *mux.Message) {
	path := r.Path()
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) < 3 {
		_ = w.SetResponse(codes.BadRequest, message.TextPlain, nil)
		return
	}
	object, instance, resource := parts[0], parts[1], parts[2]
	deviceID := r.Query().Get("deviceId")
	tenant := r.Query().Get("tenant")
	if deviceID == "" {
		_ = w.SetResponse(codes.BadRequest, message.TextPlain, nil)
		return
	}
	meta := map[string]string{"tenant": tenant, "product": object, "datatype": resource}
	_ = s.ing.Ingest(context.Background(), ingress.Message{DeviceID: deviceID, Topic: "", Payload: readAll(r), QoS: 0, Meta: meta})
	_ = w.SetResponse(codes.Changed, message.TextPlain, nil)
}

func readAll(r *mux.Message) []byte {
	b, _ := r.Body().Bytes()
	return b
}
