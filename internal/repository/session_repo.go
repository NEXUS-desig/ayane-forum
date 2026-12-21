package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// SessionRepository 管理 JWT 黑名单（登出失效）与令牌版本（改密失效）
type SessionRepository interface {
	// Blacklist 将 token 加入黑名单，TTL 为 token 剩余有效期
	Blacklist(ctx context.Context, token string, ttl time.Duration) error
	// IsBlacklisted 检查 token 是否已被拉黑
	IsBlacklisted(ctx context.Context, token string) (bool, error)
	// TokenVersion 返回用户当前令牌版本号，不存在时返回 0
	TokenVersion(ctx context.Context, userID uint64) (int64, error)
	// BumpTokenVersion 递增用户令牌版本号，使此前签发的 token 全部失效
	BumpTokenVersion(ctx context.Context, userID uint64) (int64, error)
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

func tokenVersionKey(userID uint64) string {
	return fmt.Sprintf("token_ver:%d", userID)
}

// GetTokenVersion 读取用户当前令牌版本（无记录视为 0）。
// 独立函数便于 auth_service 在只持有 *redis.Client 时复用。
func GetTokenVersion(ctx context.Context, rdb *redis.Client, userID uint64) (int64, error) {
	if rdb == nil {
		return 0, nil
	}
	v, err := rdb.Get(ctx, tokenVersionKey(userID)).Int64()
	if err != nil {
		if err == redis.Nil {
			return 0, nil
		}
		return 0, err
	}
	return v, nil
}

// BumpTokenVersionWith 递增用户令牌版本并返回新值。
func BumpTokenVersionWith(ctx context.Context, rdb *redis.Client, userID uint64) (int64, error) {
	if rdb == nil {
		return 0, nil
	}
	return rdb.Incr(ctx, tokenVersionKey(userID)).Result()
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

func (r *sessionRepository) TokenVersion(ctx context.Context, userID uint64) (int64, error) {
	return GetTokenVersion(ctx, r.rdb, userID)
}

func (r *sessionRepository) BumpTokenVersion(ctx context.Context, userID uint64) (int64, error) {
	return BumpTokenVersionWith(ctx, r.rdb, userID)
}
