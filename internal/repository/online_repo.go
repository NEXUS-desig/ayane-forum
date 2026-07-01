package repository

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	onlineKeyTTL = 60 * time.Second
)

// OnlineRepository 在线心跳与单聊未读计数（Redis 为主）
type OnlineRepository interface {
	// Heartbeat 更新在线心跳，TTL 60s
	Heartbeat(ctx context.Context, userID uint64) error
	// IsOnline 检查用户是否在线
	IsOnline(ctx context.Context, userID uint64) (bool, error)

	// GetUnread 读取某会话未读数，不存在返回 0
	GetUnread(ctx context.Context, userID, conversationID uint64) (int64, error)
	// GetAllUnread 读取该用户所有会话未读数 map[conversationID]int64
	GetAllUnread(ctx context.Context, userID uint64) (map[uint64]int64, error)
	// SetUnread 直接设置某会话未读数
	SetUnread(ctx context.Context, userID, conversationID uint64, count int64) error
	// IncrUnread 未读数 +1（field 不存在时从 0 开始）
	IncrUnread(ctx context.Context, userID, conversationID uint64) error
	// ResetUnread 重置某会话未读数为 0（删除 field）
	ResetUnread(ctx context.Context, userID, conversationID uint64) error
	// ReplaceAllUnread 用给定 map 覆盖该用户的未读 hash（先删后写）
	ReplaceAllUnread(ctx context.Context, userID uint64, m map[uint64]int64) error
}

type onlineRepository struct {
	rdb *redis.Client
}

func NewOnlineRepository(rdb *redis.Client) OnlineRepository {
	return &onlineRepository{rdb: rdb}
}

func onlineKey(userID uint64) string {
	return fmt.Sprintf("online:%d", userID)
}

func unreadKey(userID uint64) string {
	return fmt.Sprintf("unread:%d", userID)
}

func (r *onlineRepository) Heartbeat(ctx context.Context, userID uint64) error {
	return r.rdb.Set(ctx, onlineKey(userID), "1", onlineKeyTTL).Err()
}

func (r *onlineRepository) IsOnline(ctx context.Context, userID uint64) (bool, error) {
	n, err := r.rdb.Exists(ctx, onlineKey(userID)).Result()
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

func (r *onlineRepository) GetUnread(ctx context.Context, userID, conversationID uint64) (int64, error) {
	v, err := r.rdb.HGet(ctx, unreadKey(userID), strconv.FormatUint(conversationID, 10)).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return 0, nil
		}
		return 0, err
	}
	return strconv.ParseInt(v, 10, 64)
}

func (r *onlineRepository) GetAllUnread(ctx context.Context, userID uint64) (map[uint64]int64, error) {
	m, err := r.rdb.HGetAll(ctx, unreadKey(userID)).Result()
	if err != nil {
		return nil, err
	}
	out := make(map[uint64]int64, len(m))
	for k, v := range m {
		cid, err := strconv.ParseUint(k, 10, 64)
		if err != nil {
			continue
		}
		cnt, _ := strconv.ParseInt(v, 10, 64)
		out[cid] = cnt
	}
	return out, nil
}

func (r *onlineRepository) SetUnread(ctx context.Context, userID, conversationID uint64, count int64) error {
	return r.rdb.HSet(ctx, unreadKey(userID), strconv.FormatUint(conversationID, 10), count).Err()
}

func (r *onlineRepository) IncrUnread(ctx context.Context, userID, conversationID uint64) error {
	return r.rdb.HIncrBy(ctx, unreadKey(userID), strconv.FormatUint(conversationID, 10), 1).Err()
}

func (r *onlineRepository) ResetUnread(ctx context.Context, userID, conversationID uint64) error {
	return r.rdb.HDel(ctx, unreadKey(userID), strconv.FormatUint(conversationID, 10)).Err()
}

// ReplaceAllUnread 用 TxPipeline 原子地先删后写，保证覆盖语义
func (r *onlineRepository) ReplaceAllUnread(ctx context.Context, userID uint64, m map[uint64]int64) error {
	key := unreadKey(userID)
	pipe := r.rdb.TxPipeline()
	pipe.Del(ctx, key)
	if len(m) > 0 {
		fields := make(map[string]interface{}, len(m))
		for cid, cnt := range m {
			fields[strconv.FormatUint(cid, 10)] = cnt
		}
		pipe.HSet(ctx, key, fields)
	}
	_, err := pipe.Exec(ctx)
	return err
}
