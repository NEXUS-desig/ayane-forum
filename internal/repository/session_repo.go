package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// SessionRepository 管理 JWT 黑名单（登出失效），spec §3.2
type SessionRepository interface {
	// Blacklist 将 token 加入黑名单，TTL 为 token 剩余有效期
	Blacklist(ctx context.Context, token string, ttl time.Duration) error
	// IsBlacklisted 检查 token 是否已被拉黑
	IsBlacklisted(ctx context.Context, token string) (bool, error)
}

type sessionRepository struct {
	rdb *redis.Client
}

// NewSessionRepository 创建会话黑名单仓库
func NewSessionRepository(rdb *redis.Client) SessionRepository {
	return &sessionRepository{rdb: rdb}
}

func sessionKey(token string) string {
	return fmt.Sprintf("session:%s", token)
}

func (r *sessionRepository) Blacklist(ctx context.Context, token string, ttl time.Duration) error {
	if ttl <= 0 {
		// token 已过期，无需再拉黑
		return nil
	}
	return r.rdb.Set(ctx, sessionKey(token), "1", ttl).Err()
}

func (r *sessionRepository) IsBlacklisted(ctx context.Context, token string) (bool, error) {
	n, err := r.rdb.Exists(ctx, sessionKey(token)).Result()
	if err != nil {
		return false, err
	}
	return n > 0, nil
}
