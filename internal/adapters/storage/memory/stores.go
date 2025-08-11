package memory

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"sort"
	"strings"
	"sync"
	"time"

	"go-iot/internal/domain"
	"go-iot/internal/ports"
)

// UserStore 内存用户存储
type UserStore struct {
	mu         sync.RWMutex
	users      map[string]*domain.User // key: userID
	byUsername map[string]string       // key: username, value: userID
}

// NewUserStore 创建内存用户存储
func NewUserStore() *UserStore {
	store := &UserStore{
		users:      make(map[string]*domain.User),
		byUsername: make(map[string]string),
	}

	// 创建默认用户
	store.createDefaultUsers()
	return store
}

func (s *UserStore) createDefaultUsers() {
	now := time.Now()
	hash := sha256.Sum256([]byte("admin123"))
	password := hex.EncodeToString(hash[:])

	admin := &domain.User{
		ID:        "admin",
		Username:  "admin",
		Email:     "admin@example.com",
		Password:  password,
		Roles:     []string{domain.RoleAdmin},
		TenantID:  "system",
		IsActive:  true,
		CreatedAt: now,
		UpdatedAt: now,
	}

	tenant1 := &domain.User{
		ID:        "tenant1",
		Username:  "tenant1",
		Email:     "tenant1@example.com",
		Password:  password,
		Roles:     []string{domain.RoleTenant},
		TenantID:  "tenant1",
		IsActive:  true,
		CreatedAt: now,
		UpdatedAt: now,
	}

	s.users["admin"] = admin
	s.users["tenant1"] = tenant1
	s.byUsername["admin"] = "admin"
	s.byUsername["tenant1"] = "tenant1"
}

func (s *UserStore) GetByUsername(ctx context.Context, username string) (*domain.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	userID, exists := s.byUsername[username]
	if !exists {
		return nil, errors.New("user not found")
	}

	user := s.users[userID]
	if user == nil {
		return nil, errors.New("user not found")
	}

	// 复制用户对象以避免并发问题
	userCopy := *user
	return &userCopy, nil
}

func (s *UserStore) GetByID(ctx context.Context, userID string) (*domain.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	user, exists := s.users[userID]
	if !exists {
		return nil, errors.New("user not found")
	}

	userCopy := *user
	return &userCopy, nil
}

func (s *UserStore) Create(ctx context.Context, user *domain.User) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.users[user.ID]; exists {
		return errors.New("user already exists")
	}

	if _, exists := s.byUsername[user.Username]; exists {
		return errors.New("username already exists")
	}

	s.users[user.ID] = user
	s.byUsername[user.Username] = user.ID
	return nil
}

func (s *UserStore) Update(ctx context.Context, userID string, user *domain.User) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	existing, exists := s.users[userID]
	if !exists {
		return errors.New("user not found")
	}

	// 如果用户名变更，更新索引
	if existing.Username != user.Username {
		delete(s.byUsername, existing.Username)
		s.byUsername[user.Username] = userID
	}

	user.ID = userID
	user.UpdatedAt = time.Now()
	s.users[userID] = user
	return nil
}

func (s *UserStore) Delete(ctx context.Context, userID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	user, exists := s.users[userID]
	if !exists {
		return errors.New("user not found")
	}

	delete(s.users, userID)
	delete(s.byUsername, user.Username)
	return nil
}

func (s *UserStore) List(ctx context.Context, filter ports.UserFilter) ([]domain.User, int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var users []domain.User
	for _, user := range s.users {
		// 应用过滤器
		if filter.Username != "" && !strings.Contains(user.Username, filter.Username) {
			continue
		}
		if filter.TenantID != "" && user.TenantID != filter.TenantID {
			continue
		}
		if filter.Role != "" {
			hasRole := false
			for _, role := range user.Roles {
				if role == filter.Role {
					hasRole = true
					break
				}
			}
			if !hasRole {
				continue
			}
		}
		if filter.IsActive != nil && user.IsActive != *filter.IsActive {
			continue
		}

		userCopy := *user
		users = append(users, userCopy)
	}

	// 排序
	sort.Slice(users, func(i, j int) bool {
		return users[i].CreatedAt.After(users[j].CreatedAt)
	})

	total := len(users)

	// 分页
	start := filter.Page * filter.Size
	end := start + filter.Size
	if start > total {
		return []domain.User{}, total, nil
	}
	if end > total {
		end = total
	}

	return users[start:end], total, nil
}

// DeviceStore 内存设备存储
type DeviceStore struct {
	mu      sync.RWMutex
	devices map[string]*domain.DeviceInfo
}

// NewDeviceStore 创建内存设备存储
func NewDeviceStore() *DeviceStore {
	store := &DeviceStore{
		devices: make(map[string]*domain.DeviceInfo),
	}

	// 创建示例设备
	store.createSampleDevices()
	return store
}

func (s *DeviceStore) createSampleDevices() {
	now := time.Now()

	devices := []*domain.DeviceInfo{
		{
			ID:          "device001",
			Name:        "温湿度传感器001",
			ProductID:   "sensor_th",
			TenantID:    "tenant1",
			Status:      "online",
			LastSeen:    &now,
			Description: "办公室温湿度传感器",
			CreatedAt:   now,
			UpdatedAt:   now,
		},
		{
			ID:          "device002",
			Name:        "智能门锁002",
			ProductID:   "smart_lock",
			TenantID:    "tenant1",
			Status:      "offline",
			LastSeen:    &now,
			Description: "前门智能门锁",
			CreatedAt:   now,
			UpdatedAt:   now,
		},
	}

	for _, device := range devices {
		s.devices[device.ID] = device
	}
}

func (s *DeviceStore) GetByID(ctx context.Context, deviceID string) (*domain.DeviceInfo, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	device, exists := s.devices[deviceID]
	if !exists {
		return nil, errors.New("device not found")
	}

	deviceCopy := *device
	return &deviceCopy, nil
}

func (s *DeviceStore) Create(ctx context.Context, device *domain.DeviceInfo) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.devices[device.ID]; exists {
		return errors.New("device already exists")
	}

	s.devices[device.ID] = device
	return nil
}

func (s *DeviceStore) Update(ctx context.Context, deviceID string, device *domain.DeviceInfo) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.devices[deviceID]; !exists {
		return errors.New("device not found")
	}

	device.ID = deviceID
	s.devices[deviceID] = device
	return nil
}

func (s *DeviceStore) Delete(ctx context.Context, deviceID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.devices[deviceID]; !exists {
		return errors.New("device not found")
	}

	delete(s.devices, deviceID)
	return nil
}

func (s *DeviceStore) List(ctx context.Context, filter ports.DeviceFilter) ([]domain.DeviceInfo, int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var devices []domain.DeviceInfo
	for _, device := range s.devices {
		// 应用过滤器
		if filter.DeviceID != "" && !strings.Contains(device.ID, filter.DeviceID) {
			continue
		}
		if filter.Name != "" && !strings.Contains(device.Name, filter.Name) {
			continue
		}
		if filter.ProductID != "" && device.ProductID != filter.ProductID {
			continue
		}
		if filter.TenantID != "" && device.TenantID != filter.TenantID {
			continue
		}
		if filter.Status != "" && device.Status != filter.Status {
			continue
		}

		deviceCopy := *device
		devices = append(devices, deviceCopy)
	}

	// 排序
	sort.Slice(devices, func(i, j int) bool {
		return devices[i].CreatedAt.After(devices[j].CreatedAt)
	})

	total := len(devices)

	// 分页
	start := filter.Page * filter.Size
	end := start + filter.Size
	if start > total {
		return []domain.DeviceInfo{}, total, nil
	}
	if end > total {
		end = total
	}

	return devices[start:end], total, nil
}

// AuditStore 内存审计日志存储
type AuditStore struct {
	mu   sync.RWMutex
	logs []*domain.AuditLog
}

// NewAuditStore 创建内存审计日志存储
func NewAuditStore() *AuditStore {
	return &AuditStore{
		logs: make([]*domain.AuditLog, 0),
	}
}

func (s *AuditStore) Create(ctx context.Context, log *domain.AuditLog) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.logs = append(s.logs, log)
	return nil
}

func (s *AuditStore) List(ctx context.Context, filter ports.AuditFilter) ([]domain.AuditLog, int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var logs []domain.AuditLog
	for _, log := range s.logs {
		// 应用过滤器
		if filter.UserID != "" && log.UserID != filter.UserID {
			continue
		}
		if filter.TenantID != "" && log.TenantID != filter.TenantID {
			continue
		}
		if filter.Action != "" && !strings.Contains(log.Action, filter.Action) {
			continue
		}
		if filter.Resource != "" && log.Resource != filter.Resource {
			continue
		}
		if filter.StartTime != nil && log.Timestamp.Before(*filter.StartTime) {
			continue
		}
		if filter.EndTime != nil && log.Timestamp.After(*filter.EndTime) {
			continue
		}

		logCopy := *log
		logs = append(logs, logCopy)
	}

	// 按时间倒序排序
	sort.Slice(logs, func(i, j int) bool {
		return logs[i].Timestamp.After(logs[j].Timestamp)
	})

	total := len(logs)

	// 分页
	start := filter.Page * filter.Size
	end := start + filter.Size
	if start > total {
		return []domain.AuditLog{}, total, nil
	}
	if end > total {
		end = total
	}

	return logs[start:end], total, nil
}
