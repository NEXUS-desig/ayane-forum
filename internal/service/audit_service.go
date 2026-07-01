package service

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync"

	"forum/internal/model"
	"forum/internal/repository"
)

// AuditBufferSize 审计日志缓冲通道容量（spec §3.1：1024）
const AuditBufferSize = 1024

// AuditService 审计日志服务，异步写入，不影响主业务
type AuditService interface {
	// LogAsync 非阻塞写入审计日志，channel 满则丢弃并打 WARN
	LogAsync(userID uint64, action, targetType string, targetID uint64, detail, ip string)
	// Close 优雅关闭，排空剩余日志后退出消费 goroutine（main.go shutdown 时调用）
	Close()
}

type auditService struct {
	repo   repository.AuditRepository
	logger *slog.Logger
	ch     chan *model.AuditLog
	stop   chan struct{}
	done   chan struct{}
	once   sync.Once
}

// NewAuditService 创建审计服务并启动消费 goroutine
func NewAuditService(repo repository.AuditRepository, logger *slog.Logger) AuditService {
	s := &auditService{
		repo:   repo,
		logger: logger,
		ch:     make(chan *model.AuditLog, AuditBufferSize),
		stop:   make(chan struct{}),
		done:   make(chan struct{}),
	}
	go s.consume()
	return s
}

func (s *auditService) LogAsync(userID uint64, action, targetType string, targetID uint64, detail, ip string) {
	log := &model.AuditLog{
		UserID:     userID,
		Action:     action,
		TargetType: targetType,
		TargetID:   targetID,
		Detail:     detail,
		IP:         ip,
	}
	select {
	case s.ch <- log:
	default:
		s.logger.Warn("audit channel full, dropping log",
			"action", action, "target_type", targetType, "target_id", targetID)
	}
}

// consume 单个消费 goroutine，从 channel 取日志写库
func (s *auditService) consume() {
	defer close(s.done)
	for {
		select {
		case log := <-s.ch:
			s.write(context.Background(), log)
		case <-s.stop:
			s.drain()
			return
		}
	}
}

// drain 关闭信号到达后，排空 channel 中已缓冲的日志
func (s *auditService) drain() {
	for {
		select {
		case log := <-s.ch:
			s.write(context.Background(), log)
		default:
			return
		}
	}
}

func (s *auditService) write(ctx context.Context, log *model.AuditLog) {
	if err := s.repo.Create(ctx, log); err != nil {
		s.logger.Error("audit log write failed", "error", err, "action", log.Action)
	}
}

// Close 通知消费 goroutine 停止并阻塞等待其排空退出
func (s *auditService) Close() {
	s.once.Do(func() {
		close(s.stop)
	})
	<-s.done
}

// toJSON 将任意值序列化为 JSON 字符串，用于审计 detail 快照
func toJSON(v interface{}) string {
	b, err := json.Marshal(v)
	if err != nil {
		return ""
	}
	return string(b)
}
