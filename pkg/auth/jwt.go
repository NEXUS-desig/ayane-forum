package auth

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Claims 自定义 JWT 载荷，包含用户 ID 与角色
type Claims struct {
	UserID uint64 `json:"uid"`
	Role   int8   `json:"role"`
	jwt.RegisteredClaims
}

// JWTIssuer 负责签发与校验 JWT
type JWTIssuer struct {
	Secret string
	TTL    time.Duration
	Issuer string
}

// Issue 签发一个带过期时间的 token
func (j *JWTIssuer) Issue(userID uint64, role int8) (string, error) {
	now := time.Now()
	claims := Claims{
		UserID: userID,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    j.Issuer,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(j.TTL)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(j.Secret))
}

// Verify 校验 token 并返回 claims
func (j *JWTIssuer) Verify(tokenStr string) (*Claims, error) {
	if tokenStr == "" {
		return nil, errors.New("empty token")
	}
	claims := &Claims{}
	_, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(j.Secret), nil
	})
	if err != nil {
		return nil, err
	}
	return claims, nil
}
