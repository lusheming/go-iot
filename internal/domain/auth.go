// Package domain 定义IoT平台的核心领域模型
//
// 此包包含了IoT管理平台的核心业务实体和领域逻辑，主要包括：
// 1. 用户管理模型 - User、Tenant、Role
// 2. 权限控制系统 - RBAC权限模型
// 3. 认证授权 - JWT令牌声明
// 4. 审计追踪 - 操作日志记录
// 5. 设备信息 - 扩展的设备属性
//
// 设计原则：
// - 领域驱动设计（DDD）- 核心业务逻辑在领域层
// - 充血模型 - 实体包含业务行为方法
// - 不变性保护 - 关键业务规则的强制约束
// - 明确的权限模型 - 基于角色的访问控制
package domain

import "time"

// ===== 用户与租户管理 =====

// User 用户实体
//
// 代表系统中的一个用户，包含完整的身份信息和权限配置。
// 支持多租户访问和基于角色的权限控制。
//
// 核心特性：
// - 多角色支持：一个用户可以拥有多个角色
// - 多租户访问：用户可以访问多个租户的资源
// - 状态管理：支持用户启用/禁用
// - 权限检查：内置权限和角色验证方法
type User struct {
	ID        string    `json:"id"`                // 用户唯一标识
	Username  string    `json:"username"`          // 用户名，用于登录
	Email     string    `json:"email"`             // 邮箱地址
	Password  string    `json:"-"`                 // 密码哈希，不在JSON中序列化
	Roles     []string  `json:"roles"`             // 用户角色列表，如["admin", "tenant"]
	TenantID  string    `json:"tenantId"`          // 主租户ID，用户归属的默认租户
	Tenants   []Tenant  `json:"tenants,omitempty"` // 用户可访问的租户列表
	IsActive  bool      `json:"isActive"`          // 用户状态，false表示已禁用
	CreatedAt time.Time `json:"createdAt"`         // 创建时间
	UpdatedAt time.Time `json:"updatedAt"`         // 最后更新时间
}

// Tenant 租户实体
//
// 代表一个独立的业务租户，实现多租户数据隔离。
// 每个租户拥有独立的设备、用户和数据空间。
//
// 多租户设计原则：
// - 数据隔离：不同租户的数据完全分离
// - 权限隔离：用户只能访问授权的租户资源
// - 独立管理：每个租户可以独立管理用户和设备
type Tenant struct {
	ID          string    `json:"id"`          // 租户唯一标识
	Name        string    `json:"name"`        // 租户显示名称
	Description string    `json:"description"` // 租户描述信息
	IsActive    bool      `json:"isActive"`    // 租户状态，false表示已禁用
	CreatedAt   time.Time `json:"createdAt"`   // 创建时间
	UpdatedAt   time.Time `json:"updatedAt"`   // 最后更新时间
}

// Role 角色实体
//
// 定义了一组权限的集合，用于实现基于角色的访问控制（RBAC）。
// 角色是权限的载体，用户通过角色获得相应的操作权限。
type Role struct {
	Name        string   `json:"name"`        // 角色名称，如"admin"、"tenant"
	Description string   `json:"description"` // 角色描述
	Permissions []string `json:"permissions"` // 角色包含的权限列表
}

// ===== 认证与授权 =====

// JWTClaims JWT令牌声明
//
// 定义了JWT访问令牌中包含的用户身份和权限信息。
// 这些信息在用户认证后会被编码到JWT中，供后续API调用验证。
//
// 安全考虑：
// - 包含过期时间，避免令牌长期有效
// - 包含颁发时间，支持令牌撤销策略
// - 权限信息冗余存储，减少数据库查询
type JWTClaims struct {
	UserID   string   `json:"userId"`   // 用户ID
	Username string   `json:"username"` // 用户名
	TenantID string   `json:"tenantId"` // 当前活跃租户ID
	Roles    []string `json:"roles"`    // 用户角色列表
	Exp      int64    `json:"exp"`      // 过期时间戳
	Iat      int64    `json:"iat"`      // 颁发时间戳
}

// ===== 审计日志 =====

// AuditLog 审计日志实体
//
// 记录用户在系统中的所有重要操作，用于安全审计和合规要求。
// 提供完整的操作追踪链路，支持问题排查和责任追溯。
//
// 审计原则：
// - 全覆盖：记录所有重要业务操作
// - 不可篡改：日志一旦写入不可修改
// - 详细记录：包含操作上下文和详细信息
// - 隐私保护：敏感数据脱敏处理
type AuditLog struct {
	ID        string                 `json:"id"`        // 日志唯一标识
	UserID    string                 `json:"userId"`    // 操作用户ID
	Username  string                 `json:"username"`  // 操作用户名
	TenantID  string                 `json:"tenantId"`  // 操作所在租户
	Action    string                 `json:"action"`    // 操作类型，如"user.login"、"device.create"
	Resource  string                 `json:"resource"`  // 操作对象，如具体的设备ID或用户ID
	Details   map[string]interface{} `json:"details"`   // 操作详细信息，JSON格式存储
	IP        string                 `json:"ip"`        // 操作来源IP地址
	UserAgent string                 `json:"userAgent"` // 用户代理信息
	Timestamp time.Time              `json:"timestamp"` // 操作时间戳
}

// ===== 设备管理 =====

// DeviceInfo 设备信息扩展
//
// 扩展的设备信息模型，包含了设备的完整属性和状态信息。
// 支持多租户设备管理和设备生命周期追踪。
//
// 设备管理特性：
// - 多租户归属：设备归属特定租户
// - 状态追踪：实时状态和最后上线时间
// - 元数据存储：灵活的扩展属性支持
// - 产品分类：按产品类型组织设备
type DeviceInfo struct {
	ID          string                 `json:"id"`          // 设备唯一标识
	Name        string                 `json:"name"`        // 设备显示名称
	ProductID   string                 `json:"productId"`   // 所属产品ID，用于设备分类
	TenantID    string                 `json:"tenantId"`    // 所属租户ID
	Status      string                 `json:"status"`      // 设备状态：online(在线)、offline(离线)
	LastSeen    *time.Time             `json:"lastSeen"`    // 最后上线时间，nil表示从未上线
	Metadata    map[string]interface{} `json:"metadata"`    // 设备元数据，存储扩展属性
	Description string                 `json:"description"` // 设备描述信息
	CreatedAt   time.Time              `json:"createdAt"`   // 设备创建时间
	UpdatedAt   time.Time              `json:"updatedAt"`   // 最后更新时间
}

// ===== 权限常量定义 =====

// 设备相关权限
const (
	PermissionDeviceRead   = "device:read"   // 设备查看权限
	PermissionDeviceWrite  = "device:write"  // 设备编辑权限
	PermissionDeviceDelete = "device:delete" // 设备删除权限
)

// 设备影子相关权限
const (
	PermissionShadowRead  = "shadow:read"  // 影子查看权限
	PermissionShadowWrite = "shadow:write" // 影子编辑权限
)

// 命令下发权限
const (
	PermissionCommandSend = "command:send" // 命令发送权限
)

// 用户管理相关权限
const (
	PermissionUserRead   = "user:read"   // 用户查看权限
	PermissionUserWrite  = "user:write"  // 用户编辑权限
	PermissionUserDelete = "user:delete" // 用户删除权限
)

// 租户管理相关权限
const (
	PermissionTenantRead  = "tenant:read"  // 租户查看权限
	PermissionTenantWrite = "tenant:write" // 租户编辑权限
)

// 审计日志权限
const (
	PermissionAuditRead = "audit:read" // 审计日志查看权限
)

// ===== 角色常量定义 =====

const (
	RoleAdmin    = "admin"    // 系统管理员：拥有所有权限
	RoleTenant   = "tenant"   // 租户管理员：管理租户内资源
	RoleOperator = "operator" // 操作员：设备操作权限
	RoleViewer   = "viewer"   // 只读用户：查看权限
)

// DefaultRoles 预定义角色权限映射
//
// 定义了系统中的标准角色及其对应的权限集合。
// 采用最小权限原则，每个角色只获得必要的权限。
//
// 角色权限设计：
// - admin：系统管理员，拥有所有权限
// - tenant：租户管理员，管理租户内的设备和用户
// - operator：操作员，负责设备操作和监控
// - viewer：只读用户，仅能查看信息
var DefaultRoles = map[string]Role{
	RoleAdmin: {
		Name:        RoleAdmin,
		Description: "系统管理员",
		Permissions: []string{
			// 设备管理权限
			PermissionDeviceRead, PermissionDeviceWrite, PermissionDeviceDelete,
			// 设备影子权限
			PermissionShadowRead, PermissionShadowWrite,
			// 命令控制权限
			PermissionCommandSend,
			// 用户管理权限
			PermissionUserRead, PermissionUserWrite, PermissionUserDelete,
			// 租户管理权限
			PermissionTenantRead, PermissionTenantWrite,
			// 审计查看权限
			PermissionAuditRead,
		},
	},
	RoleTenant: {
		Name:        RoleTenant,
		Description: "租户管理员",
		Permissions: []string{
			// 设备管理权限（租户内）
			PermissionDeviceRead, PermissionDeviceWrite, PermissionDeviceDelete,
			// 设备影子权限
			PermissionShadowRead, PermissionShadowWrite,
			// 命令控制权限
			PermissionCommandSend,
			// 用户管理权限（租户内，不能删除）
			PermissionUserRead, PermissionUserWrite,
			// 审计查看权限（租户内）
			PermissionAuditRead,
		},
	},
	RoleOperator: {
		Name:        RoleOperator,
		Description: "操作员",
		Permissions: []string{
			// 设备查看和编辑权限
			PermissionDeviceRead, PermissionDeviceWrite,
			// 设备影子权限
			PermissionShadowRead, PermissionShadowWrite,
			// 命令控制权限
			PermissionCommandSend,
		},
	},
	RoleViewer: {
		Name:        RoleViewer,
		Description: "只读用户",
		Permissions: []string{
			// 仅有查看权限
			PermissionDeviceRead,
			PermissionShadowRead,
		},
	},
}

// ===== 用户实体业务方法 =====

// HasPermission 检查用户是否具有指定权限
//
// 通过遍历用户的所有角色，检查是否拥有特定权限。
// 这是RBAC权限检查的核心方法。
//
// 参数:
//
//	permission: 要检查的权限标识符
//
// 返回:
//
//	bool: true表示拥有权限，false表示没有权限
//
// 示例:
//
//	if user.HasPermission("device:read") {
//	    // 用户可以查看设备
//	}
func (u *User) HasPermission(permission string) bool {
	for _, role := range u.Roles {
		if r, exists := DefaultRoles[role]; exists {
			for _, perm := range r.Permissions {
				if perm == permission {
					return true
				}
			}
		}
	}
	return false
}

// HasRole 检查用户是否具有指定角色
//
// 检查用户的角色列表中是否包含指定角色。
//
// 参数:
//
//	role: 要检查的角色名称
//
// 返回:
//
//	bool: true表示拥有角色，false表示没有角色
//
// 示例:
//
//	if user.HasRole("admin") {
//	    // 用户是管理员
//	}
func (u *User) HasRole(role string) bool {
	for _, r := range u.Roles {
		if r == role {
			return true
		}
	}
	return false
}

// IsAdmin 检查用户是否为系统管理员
//
// 这是一个便捷方法，检查用户是否拥有admin角色。
// 系统管理员拥有最高权限，可以执行所有操作。
//
// 返回:
//
//	bool: true表示是管理员，false表示不是管理员
func (u *User) IsAdmin() bool {
	return u.HasRole(RoleAdmin)
}

// CanAccessTenant 检查用户是否可以访问指定租户
//
// 多租户权限检查，验证用户是否有权访问特定租户的资源。
//
// 访问规则：
// - 系统管理员可以访问所有租户
// - 普通用户只能访问授权的租户
// - 用户的主租户总是可以访问
//
// 参数:
//
//	tenantID: 要检查的租户ID
//
// 返回:
//
//	bool: true表示可以访问，false表示无权访问
func (u *User) CanAccessTenant(tenantID string) bool {
	// 系统管理员可以访问所有租户
	if u.IsAdmin() {
		return true
	}

	// 检查是否是用户的主租户
	if u.TenantID == tenantID {
		return true
	}

	// 检查是否在用户的授权租户列表中
	for _, tenant := range u.Tenants {
		if tenant.ID == tenantID && tenant.IsActive {
			return true
		}
	}

	return false
}
