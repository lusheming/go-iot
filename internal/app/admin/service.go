package admin

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"go-iot/internal/app/auth"
	"go-iot/internal/domain"
	"go-iot/internal/platform/logger"
	"go-iot/internal/ports"
)

// Service 管理后台服务
type Service struct {
	log         *logger.Logger
	jwtService  *auth.JWTService
	userStore   ports.UserStore
	deviceStore ports.DeviceStore
	shadowStore ports.DeviceShadowStore
	auditStore  ports.AuditStore
	ingress     ports.IngressService
}

// NewService 创建管理服务
func NewService(
	log *logger.Logger,
	jwtService *auth.JWTService,
	userStore ports.UserStore,
	deviceStore ports.DeviceStore,
	shadowStore ports.DeviceShadowStore,
	auditStore ports.AuditStore,
	ingress ports.IngressService,
) *Service {
	return &Service{
		log:         log,
		jwtService:  jwtService,
		userStore:   userStore,
		deviceStore: deviceStore,
		shadowStore: shadowStore,
		auditStore:  auditStore,
		ingress:     ingress,
	}
}

// Login 用户登录
func (s *Service) Login(ctx context.Context, username, password string) (*domain.User, string, error) {
	user, err := s.userStore.GetByUsername(ctx, username)
	if err != nil {
		return nil, "", err
	}

	if !user.IsActive {
		return nil, "", errors.New("user is not active")
	}

	// 验证密码（简化版，生产环境应使用 bcrypt）
	hashedPassword := s.hashPassword(password)
	if user.Password != hashedPassword {
		return nil, "", errors.New("invalid credentials")
	}

	// 生成 JWT 令牌
	token, err := s.jwtService.GenerateToken(user)
	if err != nil {
		return nil, "", err
	}

	// 记录审计日志
	s.auditLog(ctx, user.ID, user.Username, user.TenantID, "user.login", "user", map[string]interface{}{
		"username": username,
	}, "", "")

	return user, token, nil
}

// GetDevices 获取设备列表
func (s *Service) GetDevices(ctx context.Context, userClaims *domain.JWTClaims, filter ports.DeviceFilter) ([]domain.DeviceInfo, int, error) {
	// 权限检查
	if !s.hasPermission(userClaims, domain.PermissionDeviceRead) {
		return nil, 0, errors.New("permission denied")
	}

	// 多租户过滤
	if !s.isAdmin(userClaims) {
		filter.TenantID = userClaims.TenantID
	}

	devices, total, err := s.deviceStore.List(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	return devices, total, nil
}

// CreateDevice 创建设备
func (s *Service) CreateDevice(ctx context.Context, userClaims *domain.JWTClaims, device *domain.DeviceInfo) error {
	if !s.hasPermission(userClaims, domain.PermissionDeviceWrite) {
		return errors.New("permission denied")
	}

	// 设置租户 ID
	if !s.isAdmin(userClaims) {
		device.TenantID = userClaims.TenantID
	}

	device.CreatedAt = time.Now()
	device.UpdatedAt = time.Now()

	err := s.deviceStore.Create(ctx, device)
	if err != nil {
		return err
	}

	// 审计日志
	s.auditLog(ctx, userClaims.UserID, userClaims.Username, userClaims.TenantID,
		"device.create", "device", map[string]interface{}{
			"deviceId": device.ID,
			"name":     device.Name,
		}, "", "")

	return nil
}

// UpdateDevice 更新设备
func (s *Service) UpdateDevice(ctx context.Context, userClaims *domain.JWTClaims, deviceID string, updates *domain.DeviceInfo) error {
	if !s.hasPermission(userClaims, domain.PermissionDeviceWrite) {
		return errors.New("permission denied")
	}

	// 检查设备是否属于当前租户
	existing, err := s.deviceStore.GetByID(ctx, deviceID)
	if err != nil {
		return err
	}

	if !s.isAdmin(userClaims) && existing.TenantID != userClaims.TenantID {
		return errors.New("device not found")
	}

	updates.UpdatedAt = time.Now()

	err = s.deviceStore.Update(ctx, deviceID, updates)
	if err != nil {
		return err
	}

	// 审计日志
	s.auditLog(ctx, userClaims.UserID, userClaims.Username, userClaims.TenantID,
		"device.update", "device", map[string]interface{}{
			"deviceId": deviceID,
		}, "", "")

	return nil
}

// DeleteDevice 删除设备
func (s *Service) DeleteDevice(ctx context.Context, userClaims *domain.JWTClaims, deviceID string) error {
	if !s.hasPermission(userClaims, domain.PermissionDeviceDelete) {
		return errors.New("permission denied")
	}

	// 检查设备是否属于当前租户
	existing, err := s.deviceStore.GetByID(ctx, deviceID)
	if err != nil {
		return err
	}

	if !s.isAdmin(userClaims) && existing.TenantID != userClaims.TenantID {
		return errors.New("device not found")
	}

	err = s.deviceStore.Delete(ctx, deviceID)
	if err != nil {
		return err
	}

	// 审计日志
	s.auditLog(ctx, userClaims.UserID, userClaims.Username, userClaims.TenantID,
		"device.delete", "device", map[string]interface{}{
			"deviceId": deviceID,
		}, "", "")

	return nil
}

// GetShadow 获取设备影子
func (s *Service) GetShadow(ctx context.Context, userClaims *domain.JWTClaims, deviceID string) (ports.DeviceShadow, error) {
	if !s.hasPermission(userClaims, domain.PermissionShadowRead) {
		return ports.DeviceShadow{}, errors.New("permission denied")
	}

	// TODO: 检查设备权限
	shadow, err := s.shadowStore.Get(ctx, deviceID)
	if err != nil {
		return ports.DeviceShadow{}, err
	}

	return shadow, nil
}

// UpdateDesired 更新期望状态
func (s *Service) UpdateDesired(ctx context.Context, userClaims *domain.JWTClaims, deviceID string, desired map[string]any) error {
	if !s.hasPermission(userClaims, domain.PermissionShadowWrite) {
		return errors.New("permission denied")
	}

	err := s.ingress.UpdateDesired(ctx, deviceID, desired)
	if err != nil {
		return err
	}

	// 审计日志
	s.auditLog(ctx, userClaims.UserID, userClaims.Username, userClaims.TenantID,
		"shadow.update_desired", "shadow", map[string]interface{}{
			"deviceId": deviceID,
			"desired":  desired,
		}, "", "")

	return nil
}

// SendCommand 发送命令
func (s *Service) SendCommand(ctx context.Context, userClaims *domain.JWTClaims, deviceID string, payload []byte) error {
	if !s.hasPermission(userClaims, domain.PermissionCommandSend) {
		return errors.New("permission denied")
	}

	err := s.ingress.SendCommand(ctx, deviceID, payload)
	if err != nil {
		return err
	}

	// 审计日志
	s.auditLog(ctx, userClaims.UserID, userClaims.Username, userClaims.TenantID,
		"command.send", "command", map[string]interface{}{
			"deviceId": deviceID,
			"payload":  string(payload),
		}, "", "")

	return nil
}

// GetAuditLogs 获取审计日志
func (s *Service) GetAuditLogs(ctx context.Context, userClaims *domain.JWTClaims, filter ports.AuditFilter) ([]domain.AuditLog, int, error) {
	if !s.hasPermission(userClaims, domain.PermissionAuditRead) {
		return nil, 0, errors.New("permission denied")
	}

	// 多租户过滤
	if !s.isAdmin(userClaims) {
		filter.TenantID = userClaims.TenantID
	}

	logs, total, err := s.auditStore.List(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	return logs, total, nil
}

// 辅助方法

func (s *Service) hasPermission(userClaims *domain.JWTClaims, permission string) bool {
	for _, role := range userClaims.Roles {
		if r, exists := domain.DefaultRoles[role]; exists {
			for _, perm := range r.Permissions {
				if perm == permission {
					return true
				}
			}
		}
	}
	return false
}

func (s *Service) isAdmin(userClaims *domain.JWTClaims) bool {
	for _, role := range userClaims.Roles {
		if role == domain.RoleAdmin {
			return true
		}
	}
	return false
}

func (s *Service) hashPassword(password string) string {
	hash := sha256.Sum256([]byte(password))
	return hex.EncodeToString(hash[:])
}

func (s *Service) auditLog(ctx context.Context, userID, username, tenantID, action, resource string, details map[string]interface{}, ip, userAgent string) {
	if s.auditStore == nil {
		return
	}

	log := &domain.AuditLog{
		ID:        fmt.Sprintf("%d", time.Now().UnixNano()),
		UserID:    userID,
		Username:  username,
		TenantID:  tenantID,
		Action:    action,
		Resource:  resource,
		Details:   details,
		IP:        ip,
		UserAgent: userAgent,
		Timestamp: time.Now(),
	}

	go func() {
		if err := s.auditStore.Create(context.Background(), log); err != nil {
			s.log.Error("failed to create audit log", logger.Fields{"error": err})
		}
	}()
}
