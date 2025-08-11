package auth

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"

	"go-iot/internal/domain"

	"github.com/golang-jwt/jwt/v5"
)

// JWTService JWT 认证服务
type JWTService struct {
	secretKey []byte
	expiry    time.Duration
}

// NewJWTService 创建 JWT 服务
func NewJWTService(secretKey string, expiry time.Duration) *JWTService {
	if secretKey == "" {
		// 生成随机密钥（仅用于开发环境）
		key := make([]byte, 32)
		rand.Read(key)
		secretKey = hex.EncodeToString(key)
	}

	return &JWTService{
		secretKey: []byte(secretKey),
		expiry:    expiry,
	}
}

// GenerateToken 生成 JWT 令牌
func (j *JWTService) GenerateToken(user *domain.User) (string, error) {
	now := time.Now()
	claims := jwt.MapClaims{
		"userId":   user.ID,
		"username": user.Username,
		"tenantId": user.TenantID,
		"roles":    user.Roles,
		"exp":      now.Add(j.expiry).Unix(),
		"iat":      now.Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(j.secretKey)
}

// ValidateToken 验证 JWT 令牌
func (j *JWTService) ValidateToken(tokenString string) (*domain.JWTClaims, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return j.secretKey, nil
	})

	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, errors.New("invalid token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, errors.New("invalid claims")
	}

	// 提取声明
	jwtClaims := &domain.JWTClaims{}

	if userID, ok := claims["userId"].(string); ok {
		jwtClaims.UserID = userID
	}

	if username, ok := claims["username"].(string); ok {
		jwtClaims.Username = username
	}

	if tenantID, ok := claims["tenantId"].(string); ok {
		jwtClaims.TenantID = tenantID
	}

	if roles, ok := claims["roles"].([]interface{}); ok {
		for _, role := range roles {
			if roleStr, ok := role.(string); ok {
				jwtClaims.Roles = append(jwtClaims.Roles, roleStr)
			}
		}
	}

	if exp, ok := claims["exp"].(float64); ok {
		jwtClaims.Exp = int64(exp)
	}

	if iat, ok := claims["iat"].(float64); ok {
		jwtClaims.Iat = int64(iat)
	}

	// 检查令牌是否过期
	if time.Now().Unix() > jwtClaims.Exp {
		return nil, errors.New("token expired")
	}

	return jwtClaims, nil
}

// RefreshToken 刷新令牌
func (j *JWTService) RefreshToken(tokenString string) (string, error) {
	claims, err := j.ValidateToken(tokenString)
	if err != nil {
		return "", err
	}

	// 创建新的用户信息用于生成新令牌
	user := &domain.User{
		ID:       claims.UserID,
		Username: claims.Username,
		TenantID: claims.TenantID,
		Roles:    claims.Roles,
	}

	return j.GenerateToken(user)
}
