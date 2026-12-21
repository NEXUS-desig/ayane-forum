package captcha

import (
	"context"
	"errors"
	"time"

	"github.com/mojocn/base64Captcha"
	"github.com/redis/go-redis/v9"
)

const (
	redisPrefix = "captcha:"
	ttl         = 5 * time.Minute
)

// redisStore 实现 base64Captcha.Store 接口，用 Redis 存储验证码答案。
// key: captcha:<id>，TTL 5 分钟，校验时 clear=true 即删除（一次性使用）。
type redisStore struct {
	rdb *redis.Client
}

func newRedisStore(rdb *redis.Client) *redisStore {
	return &redisStore{rdb: rdb}
}

func (s *redisStore) Set(id, value string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	return s.rdb.Set(ctx, redisPrefix+id, value, ttl).Err()
}

func (s *redisStore) Get(id string, clear bool) string {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	val, err := s.rdb.Get(ctx, redisPrefix+id).Result()
	if err != nil {
		return ""
	}
	if clear {
		s.rdb.Del(ctx, redisPrefix+id)
	}
	return val
}

func (s *redisStore) Verify(id, answer string, clear bool) bool {
	stored := s.Get(id, clear)
	return stored != "" && stored == answer
}

// Manager 图形验证码管理器：生成 + 校验。
// 验证码以 base64 PNG 形式返回前端，答案存 Redis（5 分钟有效，用一次即删）。
type Manager struct {
	store *redisStore
}

// NewManager 创建验证码管理器。rdb 用于存储验证码答案。
func NewManager(rdb *redis.Client) *Manager {
	return &Manager{store: newRedisStore(rdb)}
}

// Generate 生成一个新的图形验证码，返回 (id, base64PNG, error)。
// 5 位字符（排除易混淆的 I/O/0/1），含干扰线和噪点。
func (m *Manager) Generate() (id, b64s string, err error) {
	driver := base64Captcha.NewDriverString(
		80,                                 // height
		240,                                // width
		0,                                  // noise count（base64Captcha 按 showLineOptions 绘干扰线）
		2,                                  // show line options: 2=绘制干扰线
		5,                                  // length: 5 个字符
		"ABCDEFGHJKLMNPQRSTUVWXYZ23456789", // 排除易混淆字符 IO01
		nil, nil, nil,
	)
	c := base64Captcha.NewCaptcha(driver, m.store)
	id, b64s, _, err = c.Generate()
	return id, b64s, err
}

// Verify 校验验证码。clear=true 时无论对错都删除（一次性使用，防重放）。
func (m *Manager) Verify(id, answer string, clear bool) bool {
	// 限制 id/answer 长度，避免客户端传入超长字符串放大 Redis key 或比较开销
	if id == "" || answer == "" || len(id) > 64 || len(answer) > 16 {
		return false
	}
	return m.store.Verify(id, answer, clear)
}

// ErrInvalid 验证码错误
var ErrInvalid = errors.New("captcha invalid")
