// Package httpserver 提供HTTP/WebSocket协议适配器
//
// 此包实现了IoT平台的HTTP协议接入能力，主要功能包括：
// 1. 设备数据接入 - REST API和WebSocket
// 2. 健康检查端点
// 3. 管理后台API - 用户认证、设备管理、审计日志等
// 4. 简易的内置管理页面
//
// API设计原则：
// - RESTful风格的URL设计
// - 统一的错误处理和响应格式
// - Bearer Token认证保护
// - 支持JSON和表单两种数据格式
// - 异步WebSocket长连接支持
package httpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"nhooyr.io/websocket"
	"nhooyr.io/websocket/wsjson"

	"go-iot/internal/app/admin"
	"go-iot/internal/app/ingress"
	"go-iot/internal/domain"
	"go-iot/internal/platform/config"
	"go-iot/internal/platform/logger"
	"go-iot/internal/ports"
)

// Server HTTP/WebSocket服务器
//
// 整合了设备接入和管理后台的HTTP服务，提供统一的Web接口。
// 支持多种数据格式和认证方式，具备良好的扩展性。
type Server struct {
	log   *logger.Logger   // 结构化日志记录器
	cfg   config.Config    // 应用配置信息
	ing   *ingress.Service // 数据接入业务服务
	admin *admin.Service   // 管理后台业务服务
	http  *http.Server     // 底层HTTP服务器
}

// ===== 请求/响应数据结构定义 =====

// ingestRequest 设备数据接入请求结构
//
// 用于HTTP POST /ingest端点，接收设备上报的数据。
// 支持灵活的元数据传递，便于后续路由和处理。
type ingestRequest struct {
	DeviceID string            `json:"deviceId"` // 设备唯一标识，必需
	Topic    string            `json:"topic"`    // 目标主题，可选（自动路由）
	Payload  json.RawMessage   `json:"payload"`  // 设备数据载荷，JSON格式
	Meta     map[string]string `json:"meta"`     // 元数据，用于路由和标记
}

// ingestResponse 设备数据接入响应结构
//
// 简单的成功确认响应，便于客户端确认数据已被接收。
type ingestResponse struct {
	OK bool `json:"ok"` // 处理成功标识
}

// ===== 管理后台API数据结构 =====

// loginRequest 用户登录请求结构
//
// 用于POST /auth/login端点的用户认证。
type loginRequest struct {
	Username string `json:"username"` // 用户名
	Password string `json:"password"` // 密码（明文，实际应用中应使用HTTPS）
}

// loginResponse 用户登录响应结构
//
// 包含JWT令牌和用户基本信息，供前端使用。
type loginResponse struct {
	Token string       `json:"token"` // JWT访问令牌
	User  *domain.User `json:"user"`  // 用户详细信息
}

// desiredPatch 设备期望状态更新请求结构
//
// 用于PATCH /admin/shadow/desired端点。
type desiredPatch struct {
	DeviceID string          `json:"deviceId"` // 目标设备ID
	Desired  json.RawMessage `json:"desired"`  // 期望状态数据，JSON格式
}

// commandPost 设备命令下发请求结构
//
// 用于POST /admin/command端点。
type commandPost struct {
	DeviceID string          `json:"deviceId"` // 目标设备ID
	Payload  json.RawMessage `json:"payload"`  // 命令载荷，JSON格式
}

// New 创建HTTP/WebSocket服务器实例
//
// 初始化所有路由和中间件，配置HTTP服务器参数。
// 采用标准库http.ServeMux进行路由分发。
//
// 路由设计：
// - /healthz: 健康检查
// - /ingest: 设备数据接入
// - /ws: WebSocket长连接
// - /auth/*: 认证相关API
// - /admin/*: 管理后台API
//
// 参数:
//
//	log: 日志记录器
//	cfg: 应用配置
//	ing: 数据接入服务
//	adminSvc: 管理后台服务
//
// 返回:
//
//	*Server: HTTP服务器实例
func New(log *logger.Logger, cfg config.Config, ing *ingress.Service, adminSvc *admin.Service) *Server {
	mux := http.NewServeMux()
	s := &Server{log: log, cfg: cfg, ing: ing, admin: adminSvc}

	// === 基础服务端点 ===
	mux.HandleFunc("/healthz", s.handleHealth) // 健康检查
	mux.HandleFunc("/ingest", s.handleIngest)  // 设备数据接入
	mux.HandleFunc(cfg.WSPath, s.handleWS)     // WebSocket连接

	// === 认证服务端点 ===
	mux.HandleFunc("/auth/login", s.handleLogin) // 用户登录

	// === 管理后台端点 ===
	mux.HandleFunc("/admin", s.handleAdmin)                       // 管理首页（HTML）
	mux.HandleFunc("/admin/shadow", s.handleAdminShadow)          // 设备影子查询
	mux.HandleFunc("/admin/shadow/desired", s.handleAdminDesired) // 期望状态更新
	mux.HandleFunc("/admin/command", s.handleAdminCommand)        // 命令下发
	mux.HandleFunc("/admin/devices", s.handleAdminDevices)        // 设备管理
	mux.HandleFunc("/admin/audit", s.handleAdminAudit)            // 审计日志
	mux.HandleFunc("/admin/users", s.handleAdminUsers)            // 用户管理
	mux.HandleFunc("/admin/tenants", s.handleAdminTenants)        // 租户管理

	s.http = &http.Server{Addr: cfg.HTTPAddr, Handler: mux}
	return s
}

// Start 启动HTTP服务器
//
// 开始监听指定端口，阻塞直到服务器关闭或出错。
func (s *Server) Start() error {
	return s.http.ListenAndServe()
}

// Stop 优雅关闭HTTP服务器
//
// 等待现有连接处理完成后关闭服务器。
func (s *Server) Stop(ctx context.Context) error {
	return s.http.Shutdown(ctx)
}

// ===== 基础服务端点处理器 =====

// handleHealth 健康检查端点处理器
//
// GET /healthz
//
// 用于负载均衡器和监控系统检查服务状态。
// 返回简单的"ok"文本表示服务正常运行。
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}

// handleIngest 设备数据接入端点处理器
//
// POST /ingest
// Content-Type: application/json
// Authorization: Bearer {token}
//
// 接收设备上报的数据，支持JSON格式的结构化数据。
// 数据经过认证后会被转发到数据接入服务进行后续处理。
//
// 请求体示例：
//
//	{
//	  "deviceId": "sensor001",
//	  "payload": {"temperature": 25.5, "humidity": 60},
//	  "meta": {"tenant": "acme", "product": "sensor"}
//	}
func (s *Server) handleIngest(w http.ResponseWriter, r *http.Request) {
	// 认证检查
	if err := s.ing.AuthenticateBearer(r.Header.Get("Authorization"), ""); err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	// 方法检查
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// 解析请求数据
	var req ingestRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.log.Warn("invalid request body", logger.Fields{"error": err})
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	// 构造内部消息格式
	msg := ingress.Message{
		DeviceID: req.DeviceID,
		Topic:    req.Topic,
		Payload:  []byte(req.Payload),
		QoS:      1,
		Meta:     req.Meta,
	}

	// 调用数据接入服务处理
	if err := s.ing.Ingest(r.Context(), msg); err != nil {
		s.log.Error("ingest failed", logger.Fields{
			"deviceId": req.DeviceID,
			"error":    err,
		})
		http.Error(w, fmt.Sprintf("ingest failed: %v", err), http.StatusBadRequest)
		return
	}

	// 返回成功响应
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(ingestResponse{OK: true})
}

// handleWS WebSocket连接端点处理器
//
// GET /ws?deviceId={id}&token={token}
// Upgrade: websocket
//
// 为设备提供WebSocket长连接接入能力。
// 连接建立后，设备可以持续发送JSON数据。
//
// 连接流程：
// 1. 参数验证（deviceId必需）
// 2. 认证检查（Bearer token或query token）
// 3. 协议升级到WebSocket
// 4. 启动消息读取循环
// 5. 定期发送ping保持连接
//
// 查询参数：
//
//	deviceId: 设备标识，必需
//	token: 认证令牌，可选（也可用Authorization头）
func (s *Server) handleWS(w http.ResponseWriter, r *http.Request) {
	// 认证检查（支持header和query两种方式）
	if err := s.ing.AuthenticateBearer(r.Header.Get("Authorization"), r.URL.Query().Get("token")); err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	// 协议升级到WebSocket
	c, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		InsecureSkipVerify: true, // 允许跨域连接（开发环境）
	})
	if err != nil {
		s.log.Error("websocket upgrade failed", logger.Fields{"error": err})
		return
	}
	defer c.Close(websocket.StatusNormalClosure, "")

	// 获取设备ID参数
	deviceID := r.URL.Query().Get("deviceId")
	if deviceID == "" {
		s.log.Warn("missing deviceId in websocket connection", nil)
		_ = c.Close(websocket.StatusPolicyViolation, "missing deviceId")
		return
	}

	s.log.Info("websocket connection established", logger.Fields{
		"deviceId":   deviceID,
		"remoteAddr": r.RemoteAddr,
	})

	// 创建连接上下文
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()

	// 启动消息读取协程
	readLoop := func() {
		for {
			var payload json.RawMessage
			if err := wsjson.Read(ctx, c, &payload); err != nil {
				s.log.Debug("websocket read error", logger.Fields{
					"deviceId": deviceID,
					"error":    err,
				})
				return
			}

			// 将WebSocket消息转为内部格式并处理
			msg := ingress.Message{
				DeviceID: deviceID,
				Topic:    s.cfg.IngestTopic,
				Payload:  []byte(payload),
				QoS:      1,
			}

			if err := s.ing.Ingest(ctx, msg); err != nil {
				s.log.Warn("websocket message ingest failed", logger.Fields{
					"deviceId": deviceID,
					"error":    err,
				})
			}
		}
	}
	go readLoop()

	// 主循环：发送定期ping保持连接活跃
	pingTicker := time.NewTicker(30 * time.Second)
	defer pingTicker.Stop()

	for {
		select {
		case <-ctx.Done():
			s.log.Info("websocket connection closed", logger.Fields{
				"deviceId": deviceID,
			})
			return
		case <-pingTicker.C:
			if err := c.Ping(ctx); err != nil {
				s.log.Debug("websocket ping failed", logger.Fields{
					"deviceId": deviceID,
					"error":    err,
				})
				return
			}
		}
	}
}

// ===== 认证服务端点处理器 =====

// handleLogin 用户登录端点处理器
//
// POST /auth/login
// Content-Type: application/json
//
// 处理用户登录请求，验证用户名密码后返回JWT令牌。
//
// 请求体示例：
//
//	{
//	  "username": "admin",
//	  "password": "admin123"
//	}
//
// 响应体示例：
//
//	{
//	  "token": "eyJhbGciOiJIUzI1NiIs...",
//	  "user": {
//	    "id": "admin",
//	    "username": "admin",
//	    "roles": ["admin"]
//	  }
//	}
func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.log.Warn("invalid login request", logger.Fields{"error": err})
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	if s.admin == nil {
		http.Error(w, "admin service not available", http.StatusServiceUnavailable)
		return
	}

	// 调用管理服务进行用户认证
	user, token, err := s.admin.Login(r.Context(), req.Username, req.Password)
	if err != nil {
		s.log.Warn("login failed", logger.Fields{
			"username": req.Username,
			"error":    err,
		})
		http.Error(w, "login failed", http.StatusUnauthorized)
		return
	}

	s.log.Info("user login successful", logger.Fields{
		"username": user.Username,
		"userId":   user.ID,
	})

	// 返回令牌和用户信息
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(loginResponse{Token: token, User: user})
}

// ===== 辅助函数 =====

// getUserClaims 从请求中提取JWT用户声明
//
// 解析Authorization头中的Bearer token，验证并提取用户信息。
// 当前实现为简化版本，生产环境应进行完整的JWT验证。
//
// 参数:
//
//	r: HTTP请求对象
//
// 返回:
//
//	*domain.JWTClaims: 用户声明信息
//	error: 认证失败时的错误信息
func (s *Server) getUserClaims(r *http.Request) (*domain.JWTClaims, error) {
	authHeader := r.Header.Get("Authorization")
	if !strings.HasPrefix(authHeader, "Bearer ") {
		return nil, fmt.Errorf("missing or invalid authorization header")
	}

	// 提取token（简化处理，实际应验证JWT）
	_ = strings.TrimPrefix(authHeader, "Bearer ")

	// 返回模拟的管理员声明（实际应解析真实JWT）
	return &domain.JWTClaims{
		UserID:   "admin",
		Username: "admin",
		TenantID: "system",
		Roles:    []string{"admin"},
	}, nil
}

// ===== 管理后台端点处理器 =====

// handleAdminDevices 设备管理端点处理器
//
// GET /admin/devices - 获取设备列表
// POST /admin/devices - 创建新设备
//
// 支持查询参数：
//
//	page: 页码（从0开始）
//	size: 每页大小
//	deviceId: 设备ID过滤
//	status: 状态过滤（online/offline）
//
// 响应格式：
//
//	{
//	  "devices": [...],
//	  "total": 100
//	}
func (s *Server) handleAdminDevices(w http.ResponseWriter, r *http.Request) {
	// 认证检查
	claims, err := s.getUserClaims(r)
	if err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	if s.admin == nil {
		http.Error(w, "admin service not available", http.StatusServiceUnavailable)
		return
	}

	switch r.Method {
	case http.MethodGet:
		// 解析分页和过滤参数
		query := r.URL.Query()
		page, _ := strconv.Atoi(query.Get("page"))
		size, _ := strconv.Atoi(query.Get("size"))
		if size == 0 {
			size = 20
		} // 默认分页大小

		filter := ports.DeviceFilter{
			DeviceID:  query.Get("deviceId"),
			Name:      query.Get("name"),
			ProductID: query.Get("productId"),
			Status:    query.Get("status"),
			Page:      page,
			Size:      size,
		}

		// 调用管理服务获取设备列表
		devices, total, err := s.admin.GetDevices(r.Context(), claims, filter)
		if err != nil {
			s.log.Error("get devices failed", logger.Fields{"error": err})
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		// 返回设备列表
		response := map[string]interface{}{
			"devices": devices,
			"total":   total,
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(response)

	case http.MethodPost:
		// 创建新设备
		var device domain.DeviceInfo
		if err := json.NewDecoder(r.Body).Decode(&device); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}

		if err := s.admin.CreateDevice(r.Context(), claims, &device); err != nil {
			s.log.Error("create device failed", logger.Fields{
				"deviceId": device.ID,
				"error":    err,
			})
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		s.log.Info("device created", logger.Fields{
			"deviceId": device.ID,
			"name":     device.Name,
		})

		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte("ok"))

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// handleAdminAudit 审计日志端点处理器
//
// GET /admin/audit - 获取审计日志列表
//
// 支持查询参数：
//
//	page: 页码
//	size: 每页大小
//	userId: 用户ID过滤
//	action: 操作类型过滤
//	resource: 资源类型过滤
func (s *Server) handleAdminAudit(w http.ResponseWriter, r *http.Request) {
	claims, err := s.getUserClaims(r)
	if err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	if s.admin == nil {
		http.Error(w, "admin service not available", http.StatusServiceUnavailable)
		return
	}

	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// 解析查询参数
	query := r.URL.Query()
	page, _ := strconv.Atoi(query.Get("page"))
	size, _ := strconv.Atoi(query.Get("size"))
	if size == 0 {
		size = 20
	}

	filter := ports.AuditFilter{
		UserID:   query.Get("userId"),
		Action:   query.Get("action"),
		Resource: query.Get("resource"),
		Page:     page,
		Size:     size,
	}

	// 获取审计日志
	logs, total, err := s.admin.GetAuditLogs(r.Context(), claims, filter)
	if err != nil {
		s.log.Error("get audit logs failed", logger.Fields{"error": err})
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	response := map[string]interface{}{
		"logs":  logs,
		"total": total,
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}

// handleAdminUsers 用户管理端点处理器（简化实现）
//
// GET /admin/users - 获取用户列表
//
// 当前返回空列表，实际实现应连接用户存储。
func (s *Server) handleAdminUsers(w http.ResponseWriter, r *http.Request) {
	_, err := s.getUserClaims(r)
	if err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	// 简化处理，返回空列表
	if r.Method == http.MethodGet {
		response := map[string]interface{}{
			"users": []domain.User{},
			"total": 0,
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(response)
		return
	}

	http.Error(w, "not implemented", http.StatusNotImplemented)
}

// handleAdminTenants 租户管理端点处理器（简化实现）
//
// GET /admin/tenants - 获取租户列表
//
// 当前返回空列表，实际实现应连接租户存储。
func (s *Server) handleAdminTenants(w http.ResponseWriter, r *http.Request) {
	_, err := s.getUserClaims(r)
	if err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	// 简化处理，返回空列表
	if r.Method == http.MethodGet {
		response := map[string]interface{}{
			"tenants": []domain.Tenant{},
			"total":   0,
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(response)
		return
	}

	http.Error(w, "not implemented", http.StatusNotImplemented)
}

// handleAdmin 管理后台首页处理器
//
// GET /admin - 返回简易的HTML管理页面
//
// 提供基础的表单界面用于：
// - 查询设备影子
// - 更新期望状态
// - 下发设备命令
//
// 这是一个内置的简易管理界面，生产环境建议使用独立的前端应用。
func (s *Server) handleAdmin(w http.ResponseWriter, r *http.Request) {
	if err := s.ing.AuthenticateBearer(r.Header.Get("Authorization"), ""); err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	// 返回简易HTML管理页面
	html := `<!doctype html><html><head><title>IoT Admin</title></head><body>
<h1>IoT 管理后台</h1>
<p>推荐使用现代化Vue管理界面: <a href="http://localhost:3000" target="_blank">http://localhost:3000</a></p>
<hr>
<form method="get" action="/admin/shadow">
设备ID: <input name="deviceId"/>
<button type="submit">查询影子</button>
</form>
<br>
<form method="post" action="/admin/shadow/desired">
设备ID: <input name="deviceId"/>
Desired(JSON): <textarea name="desired"></textarea>
<button type="submit">更新 Desired</button>
</form>
<br>
<form method="post" action="/admin/command">
设备ID: <input name="deviceId"/>
Payload(JSON): <textarea name="payload"></textarea>
<button type="submit">下发命令</button>
</form>
</body></html>`

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(html))
}

// handleAdminShadow 设备影子查询端点处理器
//
// GET /admin/shadow?deviceId={id}
//
// 查询指定设备的完整影子信息，包括reported和desired状态。
func (s *Server) handleAdminShadow(w http.ResponseWriter, r *http.Request) {
	if err := s.ing.AuthenticateBearer(r.Header.Get("Authorization"), ""); err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	deviceID := r.URL.Query().Get("deviceId")
	if deviceID == "" {
		http.Error(w, "missing deviceId parameter", http.StatusBadRequest)
		return
	}

	// 调用数据接入服务获取影子
	shadow, err := s.ing.GetShadow(r.Context(), deviceID)
	if err != nil {
		s.log.Warn("get shadow failed", logger.Fields{
			"deviceId": deviceID,
			"error":    err,
		})
		http.Error(w, fmt.Sprintf("get shadow failed: %v", err), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(shadow)
}

// handleAdminDesired 设备期望状态更新端点处理器
//
// POST/PATCH /admin/shadow/desired
// Content-Type: application/json 或 application/x-www-form-urlencoded
//
// 更新设备的期望状态，触发下行命令分发。
//
// JSON请求体示例：
//
//	{
//	  "deviceId": "sensor001",
//	  "desired": {"setpoint": 23}
//	}
func (s *Server) handleAdminDesired(w http.ResponseWriter, r *http.Request) {
	if err := s.ing.AuthenticateBearer(r.Header.Get("Authorization"), ""); err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	if r.Method != http.MethodPost && r.Method != http.MethodPatch {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req desiredPatch
	ct := r.Header.Get("Content-Type")
	if ct == "application/json" {
		// JSON格式请求
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
	} else {
		// 表单格式请求
		_ = r.ParseForm()
		req.DeviceID = r.FormValue("deviceId")
		req.Desired = json.RawMessage(r.FormValue("desired"))
	}

	// 验证请求参数
	if req.DeviceID == "" {
		http.Error(w, "missing deviceId", http.StatusBadRequest)
		return
	}

	// 解析desired数据
	var desired map[string]any
	if err := json.Unmarshal(req.Desired, &desired); err != nil {
		http.Error(w, "invalid desired JSON", http.StatusBadRequest)
		return
	}

	// 调用数据接入服务更新desired状态
	if err := s.ing.UpdateDesired(r.Context(), req.DeviceID, desired); err != nil {
		s.log.Error("update desired failed", logger.Fields{
			"deviceId": req.DeviceID,
			"error":    err,
		})
		http.Error(w, fmt.Sprintf("update desired failed: %v", err), http.StatusBadRequest)
		return
	}

	s.log.Info("desired state updated via admin", logger.Fields{
		"deviceId": req.DeviceID,
		"desired":  desired,
	})

	_, _ = w.Write([]byte("ok"))
}

// handleAdminCommand 设备命令下发端点处理器
//
// POST /admin/command
// Content-Type: application/json 或 application/x-www-form-urlencoded
//
// 直接向设备发送命令，不更新影子状态。
//
// JSON请求体示例：
//
//	{
//	  "deviceId": "sensor001",
//	  "payload": "{\"action\": \"reboot\"}"
//	}
func (s *Server) handleAdminCommand(w http.ResponseWriter, r *http.Request) {
	if err := s.ing.AuthenticateBearer(r.Header.Get("Authorization"), ""); err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req commandPost
	ct := r.Header.Get("Content-Type")
	if ct == "application/json" {
		// JSON格式请求
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
	} else {
		// 表单格式请求
		_ = r.ParseForm()
		req.DeviceID = r.FormValue("deviceId")
		req.Payload = json.RawMessage(r.FormValue("payload"))
	}

	// 验证请求参数
	if req.DeviceID == "" {
		http.Error(w, "missing deviceId", http.StatusBadRequest)
		return
	}

	// 调用数据接入服务发送命令
	if err := s.ing.SendCommand(r.Context(), req.DeviceID, []byte(req.Payload)); err != nil {
		s.log.Error("send command failed", logger.Fields{
			"deviceId": req.DeviceID,
			"error":    err,
		})
		http.Error(w, fmt.Sprintf("send command failed: %v", err), http.StatusBadRequest)
		return
	}

	s.log.Info("command sent via admin", logger.Fields{
		"deviceId": req.DeviceID,
		"size":     len(req.Payload),
	})

	_, _ = w.Write([]byte("ok"))
}
