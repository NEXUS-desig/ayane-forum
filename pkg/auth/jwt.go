package auth

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Claims 自定义 JWT 载荷，包含用户 ID、角色与令牌版本号。
// TokenVersion 用于修改密码后让旧 token 立即失效（见 middleware.Auth）。
type Claims struct {
	UserID       uint64 `json:"uid"`
	Role         int8   `json:"role"`
	TokenVersion int64  `json:"ver,omitempty"`
	jwt.RegisteredClaims
}

// JWTIssuer 负责签发与校验 JWT
type JWTIssuer struct {
	Secret string
	TTL    time.Duration
	Issuer string
}

// Issue 签发一个带过期时间的 token（令牌版本为 0）
func (j *JWTIssuer) Issue(userID uint64, role int8) (string, error) {
	return j.IssueWithVersion(userID, role, 0)
}

// IssueWithVersion 签发带令牌版本号的 token；修改密码后版本号递增，旧 token 失效
func (j *JWTIssuer) IssueWithVersion(userID uint64, role int8, version int64) (string, error) {
	now := time.Now()
	claims := Claims{
		UserID:       userID,
		Role:         role,
		TokenVersion: version,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    j.Issuer,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(j.TTL)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(j.Secret))
}

// Verify 校验 token 并返回 claims。
// 仅接受 HS256；配置了 Issuer 时要求 iss 完全一致。
func (j *JWTIssuer) Verify(tokenStr string) (*Claims, error) {
	if tokenStr == "" {
		return nil, errors.New("empty token")
	}
	claims := &Claims{}
	opts := []jwt.ParserOption{
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
	}
	if j.Issuer != "" {
		opts = append(opts, jwt.WithIssuer(j.Issuer))
	}
	token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (interface{}, error) {
		if t.Method != jwt.SigningMethodHS256 {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(j.Secret), nil
	}, opts...)
	if err != nil {
		return nil, err
	}
	if !token.Valid {
		return nil, errors.New("invalid token")
	}
	return claims, nil
}
