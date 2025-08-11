package ports

import (
	"context"
	"time"

	"go-iot/internal/domain"
)

// UserStore 用户存储接口
type UserStore interface {
	GetByUsername(ctx context.Context, username string) (*domain.User, error)
	GetByID(ctx context.Context, userID string) (*domain.User, error)
	Create(ctx context.Context, user *domain.User) error
	Update(ctx context.Context, userID string, user *domain.User) error
	Delete(ctx context.Context, userID string) error
	List(ctx context.Context, filter UserFilter) ([]domain.User, int, error)
}

// DeviceStore 设备存储接口
type DeviceStore interface {
	GetByID(ctx context.Context, deviceID string) (*domain.DeviceInfo, error)
	Create(ctx context.Context, device *domain.DeviceInfo) error
	Update(ctx context.Context, deviceID string, device *domain.DeviceInfo) error
	Delete(ctx context.Context, deviceID string) error
	List(ctx context.Context, filter DeviceFilter) ([]domain.DeviceInfo, int, error)
}

// AuditStore 审计日志存储接口
type AuditStore interface {
	Create(ctx context.Context, log *domain.AuditLog) error
	List(ctx context.Context, filter AuditFilter) ([]domain.AuditLog, int, error)
}

// IngressService 数据接入服务接口
type IngressService interface {
	UpdateDesired(ctx context.Context, deviceID string, desired map[string]any) error
	SendCommand(ctx context.Context, deviceID string, payload []byte) error
}

// UserFilter 用户查询过滤器
type UserFilter struct {
	Username string
	TenantID string
	Role     string
	IsActive *bool
	Page     int
	Size     int
}

// DeviceFilter 设备查询过滤器
type DeviceFilter struct {
	DeviceID  string
	Name      string
	ProductID string
	TenantID  string
	Status    string
	Page      int
	Size      int
}

// AuditFilter 审计日志查询过滤器
type AuditFilter struct {
	UserID    string
	TenantID  string
	Action    string
	Resource  string
	StartTime *time.Time
	EndTime   *time.Time
	Page      int
	Size      int
}
