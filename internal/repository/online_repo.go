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

// 群聊未读与已读位置 Redis key
// group_unread:{user_id}  hash    field=group_id, value=未读数
// group_read:{user_id}:{group_id}  string  value=最后读到的 message_id
const (
	keyGroupUnreadFmt = "group_unread:%d"
	keyGroupReadFmt   = "group_read:%d:%d"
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

	// 群聊未读计数
	// InitGroupUnread 入群时初始化未读为 count（一般为当前群消息总数）
	InitGroupUnread(ctx context.Context, userID, groupID uint64, count int64) error
	// IncrGroupUnread 新消息到达时对某成员未读 +1
	IncrGroupUnread(ctx context.Context, userID, groupID uint64) error
	// GetGroupUnread 读取某群未读数，缺失返回 0
	GetGroupUnread(ctx context.Context, userID, groupID uint64) (int64, error)
	// GetAllGroupUnread 读取用户所有群的未读数 map
	GetAllGroupUnread(ctx context.Context, userID uint64) (map[uint64]int64, error)
	// ResetGroupUnread 用户读消息后将某群未读重置为 0
	ResetGroupUnread(ctx context.Context, userID, groupID uint64) error
	// ClearGroupUnread 删除某群未读 field（用于踢人/解散清理）
	ClearGroupUnread(ctx context.Context, userID, groupID uint64) error
	// 群已读位置
	// SetGroupRead 记录用户在某群最后读到的 message_id
	SetGroupRead(ctx context.Context, userID, groupID, messageID uint64) error
	// GetGroupRead 读取用户在某群最后读到的 message_id，缺失返回 0
	GetGroupRead(ctx context.Context, userID, groupID uint64) (uint64, error)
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

// ---------------- 群聊未读 ----------------

func (r *onlineRepository) InitGroupUnread(ctx context.Context, userID, groupID uint64, count int64) error {
	key := fmt.Sprintf(keyGroupUnreadFmt, userID)
	return r.rdb.HSet(ctx, key, strconv.FormatUint(groupID, 10), count).Err()
}

func (r *onlineRepository) IncrGroupUnread(ctx context.Context, userID, groupID uint64) error {
	key := fmt.Sprintf(keyGroupUnreadFmt, userID)
	return r.rdb.HIncrBy(ctx, key, strconv.FormatUint(groupID, 10), 1).Err()
}

func (r *onlineRepository) GetGroupUnread(ctx context.Context, userID, groupID uint64) (int64, error) {
	key := fmt.Sprintf(keyGroupUnreadFmt, userID)
	n, err := r.rdb.HGet(ctx, key, strconv.FormatUint(groupID, 10)).Int64()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return 0, nil
		}
		return 0, err
	}
	return n, nil
}

func (r *onlineRepository) GetAllGroupUnread(ctx context.Context, userID uint64) (map[uint64]int64, error) {
	key := fmt.Sprintf(keyGroupUnreadFmt, userID)
	m, err := r.rdb.HGetAll(ctx, key).Result()
	if err != nil {
		return nil, err
	}
	result := make(map[uint64]int64, len(m))
	for k, v := range m {
		gid, err := strconv.ParseUint(k, 10, 64)
		if err != nil {
			continue
		}
		n, _ := strconv.ParseInt(v, 10, 64)
		result[gid] = n
	}
	return result, nil
}

func (r *onlineRepository) ResetGroupUnread(ctx context.Context, userID, groupID uint64) error {
	key := fmt.Sprintf(keyGroupUnreadFmt, userID)
	// 写 0 而非 HDel，保证 GetAllGroupUnread 能返回所有群（含未读为 0 的）
	return r.rdb.HSet(ctx, key, strconv.FormatUint(groupID, 10), 0).Err()
}

func (r *onlineRepository) ClearGroupUnread(ctx context.Context, userID, groupID uint64) error {
	key := fmt.Sprintf(keyGroupUnreadFmt, userID)
	return r.rdb.HDel(ctx, key, strconv.FormatUint(groupID, 10)).Err()
}

// ---------------- 群已读位置 ----------------

func (r *onlineRepository) SetGroupRead(ctx context.Context, userID, groupID, messageID uint64) error {
	key := fmt.Sprintf(keyGroupReadFmt, userID, groupID)
	return r.rdb.Set(ctx, key, messageID, 0).Err()
}

func (r *onlineRepository) GetGroupRead(ctx context.Context, userID, groupID uint64) (uint64, error) {
	key := fmt.Sprintf(keyGroupReadFmt, userID, groupID)
	v, err := r.rdb.Get(ctx, key).Uint64()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return 0, nil
		}
		return 0, err
	}
	return v, nil
}
