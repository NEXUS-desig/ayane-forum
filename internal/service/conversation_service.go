package service

import (
	"context"
	"log/slog"
	"time"
	"unicode/utf8"

	"gorm.io/gorm"

	"forum/internal/model"
	"forum/internal/repository"
	apperr "forum/pkg/errors"
)

const maxMessageRunes = 5000

type ConversationService interface {
	// GetOrCreateConversation 获取或创建两个用户的单聊会话
	GetOrCreateConversation(ctx context.Context, userA, userB uint64) (*model.Conversation, error)
	// SendMessage 在指定会话中发送消息
	SendMessage(ctx context.Context, senderID, conversationID uint64, content string) (*model.Message, error)
	// SendMessageToUser 给指定用户发送消息（自动创建会话）
	SendMessageToUser(ctx context.Context, senderID, receiverID uint64, content string) (*model.Message, error)
	// ListConversations 列出用户参与的所有会话，按 last_message_at DESC
	ListConversations(ctx context.Context, userID uint64, page, size int) ([]*model.Conversation, int64, error)
	// ListMessages 列出会话消息，按 created_at ASC
	// 首次拉取（第一页）时把对方发的未读消息标记已读并同步 Redis
	ListMessages(ctx context.Context, userID, conversationID uint64, page, size int) ([]*model.Message, int64, error)
	// RecallMessage 撤回自己的消息（仅发送者本人，2 分钟内）
	RecallMessage(ctx context.Context, userID, messageID uint64) error
	// MarkRead 标记会话中对方发的消息为已读
	MarkRead(ctx context.Context, userID, conversationID uint64) error
	// GetUnreadCounts 从 Redis 读取用户的未读数 map[conversationID]int
	GetUnreadCounts(ctx context.Context, userID uint64) (map[uint64]int64, error)
	// SyncUnreadFromDB 登录时调用，从 MySQL 重算未读数并覆盖 Redis
	SyncUnreadFromDB(ctx context.Context, userID uint64) error

	// Heartbeat 更新在线心跳
	Heartbeat(ctx context.Context, userID uint64) error
	// IsOnline 检查用户是否在线
	IsOnline(ctx context.Context, userID uint64) (bool, error)
}

type conversationService struct {
	db         *gorm.DB
	convRepo   repository.ConversationRepository
	onlineRepo repository.OnlineRepository
	userRepo   repository.UserRepository
	logger     *slog.Logger
}

func NewConversationService(
	db *gorm.DB,
	convRepo repository.ConversationRepository,
	onlineRepo repository.OnlineRepository,
	userRepo repository.UserRepository,
) ConversationService {
	return &conversationService{
		db:         db,
		convRepo:   convRepo,
		onlineRepo: onlineRepo,
		userRepo:   userRepo,
		logger:     slog.Default(),
	}
}

// normalizePair 规范化两个 user_id：较小者放前
func normalizePair(a, b uint64) (uint64, uint64) {
	if a <= b {
		return a, b
	}
	return b, a
}

// isMember 校验 userID 是否为会话成员
func isMember(c *model.Conversation, userID uint64) bool {
	return c.User1ID == userID || c.User2ID == userID
}

func (s *conversationService) GetOrCreateConversation(ctx context.Context, userA, userB uint64) (*model.Conversation, error) {
	if userA == 0 || userB == 0 || userA == userB {
		return nil, apperr.ErrBadRequest
	}
	// 校验对方用户存在
	peer, err := s.userRepo.GetByID(ctx, userB)
	if err != nil {
		s.logger.Error("get peer user failed", "error", err)
		return nil, apperr.ErrInternal
	}
	if peer == nil {
		return nil, apperr.New(40401, 404, "对方用户不存在")
	}
	u1, u2 := normalizePair(userA, userB)
	conv, err := s.convRepo.GetOrCreate(ctx, u1, u2)
	if err != nil {
		s.logger.Error("get or create conversation failed", "error", err)
		return nil, apperr.ErrInternal
	}
	// 填充对方信息与未读数，前端可直接展示
	conv.OtherUser = peer
	if unreadMap, err := s.onlineRepo.GetAllUnread(ctx, userA); err == nil {
		conv.UnreadCount = int(unreadMap[conv.ID])
	}
	return conv, nil
}

func (s *conversationService) SendMessage(ctx context.Context, senderID, conversationID uint64, content string) (*model.Message, error) {
	if content == "" {
		return nil, apperr.ErrBadRequest
	}
	if utf8.RuneCountInString(content) > maxMessageRunes {
		return nil, apperr.New(40001, 400, "消息内容过长（最多 5000 字）")
	}
	conv, err := s.convRepo.GetByID(ctx, conversationID)
	if err != nil {
		s.logger.Error("get conversation failed", "error", err)
		return nil, apperr.ErrInternal
	}
	if conv == nil {
		return nil, apperr.ErrNotFound
	}
	if !isMember(conv, senderID) {
		return nil, apperr.ErrForbidden
	}

	now := time.Now()
	var msg *model.Message
	err = s.db.Transaction(func(tx *gorm.DB) error {
		m := &model.Message{
			ConversationID: conversationID,
			SenderID:       senderID,
			Content:        content,
		}
		if err := s.convRepo.CreateMessage(ctx, tx, m); err != nil {
			return err
		}
		if err := s.convRepo.UpdateLastMessageAt(ctx, tx, conversationID, now); err != nil {
			return err
		}
		msg = m
		return nil
	})
	if err != nil {
		s.logger.Error("send message tx failed", "error", err)
		return nil, apperr.ErrInternal
	}

	// 事务外更新接收方未读数 Redis（失败仅记日志，不影响消息发送）
	receiver := conv.User2ID
	if senderID == conv.User2ID {
		receiver = conv.User1ID
	}
	if err := s.onlineRepo.IncrUnread(ctx, receiver, conversationID); err != nil {
		s.logger.Warn("incr unread failed", "error", err, "receiver", receiver, "conversation", conversationID)
	}
	return msg, nil
}

func (s *conversationService) SendMessageToUser(ctx context.Context, senderID, receiverID uint64, content string) (*model.Message, error) {
	if senderID == 0 || receiverID == 0 || senderID == receiverID {
		return nil, apperr.ErrBadRequest
	}
	if content == "" {
		return nil, apperr.ErrBadRequest
	}
	conv, err := s.GetOrCreateConversation(ctx, senderID, receiverID)
	if err != nil {
		return nil, err
	}
	return s.SendMessage(ctx, senderID, conv.ID, content)
}

func (s *conversationService) ListConversations(ctx context.Context, userID uint64, page, size int) ([]*model.Conversation, int64, error) {
	if page < 1 {
		page = 1
	}
	if size <= 0 || size > 50 {
		size = 20
	}
	list, total, err := s.convRepo.ListByUser(ctx, userID, page, size)
	if err != nil {
		return nil, 0, err
	}
	if len(list) == 0 {
		return list, total, nil
	}

	// 收集会话 ID
	convIDs := make([]uint64, 0, len(list))
	for _, c := range list {
		convIDs = append(convIDs, c.ID)
	}

	// 批量获取最后消息
	lastMsgs, err := s.convRepo.GetLastMessages(ctx, convIDs)
	if err != nil {
		s.logger.Warn("get last messages failed", "error", err)
	}

	// 从 Redis 获取未读数 map[conversationID]int64
	unreadMap, err := s.onlineRepo.GetAllUnread(ctx, userID)
	if err != nil {
		s.logger.Warn("get unread counts failed", "error", err)
		unreadMap = map[uint64]int64{}
	}

	// 收集需要查询的用户 ID（对方用户 + 最后消息发送者）
	userIDSet := make(map[uint64]struct{})
	for _, c := range list {
		peerID := c.User2ID
		if userID == c.User2ID {
			peerID = c.User1ID
		}
		userIDSet[peerID] = struct{}{}
	}
	for _, m := range lastMsgs {
		userIDSet[m.SenderID] = struct{}{}
	}
	userIDs := make([]uint64, 0, len(userIDSet))
	for id := range userIDSet {
		userIDs = append(userIDs, id)
	}
	userMap, err := s.userRepo.GetByIDs(ctx, userIDs)
	if err != nil {
		s.logger.Warn("batch get users failed", "error", err)
		userMap = map[uint64]*model.User{}
	}

	// 填充富字段
	for _, c := range list {
		// 对方用户
		peerID := c.User2ID
		if userID == c.User2ID {
			peerID = c.User1ID
		}
		if u, ok := userMap[peerID]; ok {
			c.OtherUser = u
		}
		// 最后消息（已撤回消息不泄露原文）
		if m, ok := lastMsgs[c.ID]; ok {
			if m.RecalledAt != nil {
				c.LastMessage = ""
			} else {
				c.LastMessage = m.Content
			}
			if u, ok := userMap[m.SenderID]; ok {
				c.LastMessageUser = u
			}
		}
		// 未读数
		c.UnreadCount = int(unreadMap[c.ID])
	}

	return list, total, nil
}

func (s *conversationService) ListMessages(ctx context.Context, userID, conversationID uint64, page, size int) ([]*model.Message, int64, error) {
	if page < 1 {
		page = 1
	}
	if size <= 0 || size > 100 {
		size = 50
	}
	conv, err := s.convRepo.GetByID(ctx, conversationID)
	if err != nil {
		s.logger.Error("get conversation failed", "error", err)
		return nil, 0, apperr.ErrInternal
	}
	if conv == nil {
		return nil, 0, apperr.ErrNotFound
	}
	if !isMember(conv, userID) {
		return nil, 0, apperr.ErrForbidden
	}
	// 首次拉取（第一页）时把对方发的未读消息标记已读并同步 Redis
	// 先标记再列表，返回的消息反映已读状态
	if page == 1 {
		if err := s.markReadInternal(ctx, conv, userID); err != nil {
			s.logger.Warn("mark read on list failed", "error", err, "conversation", conversationID)
		}
	}
	list, total, err := s.convRepo.ListMessages(ctx, conversationID, page, size)
	if err != nil {
		s.logger.Error("list messages failed", "error", err)
		return nil, 0, apperr.ErrInternal
	}
	// 填充 IsRead 富字段；清空已撤回消息的内容（前端据 recalled_at 判断显示"已撤回"）
	for _, m := range list {
		m.IsRead = m.ReadAt != nil
		if m.RecalledAt != nil {
			m.Content = ""
		}
	}
	return list, total, nil
}

// recallTimeLimit 消息撤回时间窗口（2 分钟）
const recallTimeLimit = 2 * time.Minute

// RecallMessage 撤回私信消息。
// 规则：仅发送者本人可撤回，且须在发送后 2 分钟内。
func (s *conversationService) RecallMessage(ctx context.Context, userID, messageID uint64) error {
	msg, err := s.convRepo.GetMessageByID(ctx, messageID)
	if err != nil {
		s.logger.Error("get message failed", "error", err)
		return apperr.ErrInternal
	}
	if msg == nil {
		return apperr.ErrNotFound
	}
	if msg.SenderID != userID {
		return apperr.ErrForbidden
	}
	if msg.RecalledAt != nil {
		return apperr.New(40009, 400, "该消息已撤回")
	}
	if time.Since(msg.CreatedAt) > recallTimeLimit {
		return apperr.New(40010, 400, "超过 2 分钟，无法撤回")
	}
	now := time.Now()
	ok, err := s.convRepo.RecallMessage(ctx, nil, messageID, now)
	if err != nil {
		s.logger.Error("recall message failed", "error", err)
		return apperr.ErrInternal
	}
	if !ok {
		// 并发撤回：已被其他请求撤回
		return apperr.New(40009, 400, "该消息已撤回")
	}
	return nil
}

func (s *conversationService) MarkRead(ctx context.Context, userID, conversationID uint64) error {
	conv, err := s.convRepo.GetByID(ctx, conversationID)
	if err != nil {
		s.logger.Error("get conversation failed", "error", err)
		return apperr.ErrInternal
	}
	if conv == nil {
		return apperr.ErrNotFound
	}
	if !isMember(conv, userID) {
		return apperr.ErrForbidden
	}
	return s.markReadInternal(ctx, conv, userID)
}

// markReadInternal 标记会话中对方发的未读消息为已读，并重置 Redis 未读数
func (s *conversationService) markReadInternal(ctx context.Context, conv *model.Conversation, userID uint64) error {
	now := time.Now()
	_, err := s.convRepo.MarkMessagesRead(ctx, nil, conv.ID, userID, now)
	if err != nil {
		s.logger.Error("mark messages read failed", "error", err)
		return apperr.ErrInternal
	}
	// 无论本次是否有未读消息，都重置 Redis 未读数，避免残留
	if err := s.onlineRepo.ResetUnread(ctx, userID, conv.ID); err != nil {
		s.logger.Warn("reset unread failed", "error", err, "conversation", conv.ID)
	}
	return nil
}

func (s *conversationService) GetUnreadCounts(ctx context.Context, userID uint64) (map[uint64]int64, error) {
	return s.onlineRepo.GetAllUnread(ctx, userID)
}

func (s *conversationService) SyncUnreadFromDB(ctx context.Context, userID uint64) error {
	m, err := s.convRepo.CountUnreadByUser(ctx, userID)
	if err != nil {
		s.logger.Error("count unread from db failed", "error", err)
		return apperr.ErrInternal
	}
	if err := s.onlineRepo.ReplaceAllUnread(ctx, userID, m); err != nil {
		s.logger.Error("replace unread redis failed", "error", err)
		return apperr.ErrInternal
	}
	return nil
}

func (s *conversationService) Heartbeat(ctx context.Context, userID uint64) error {
	return s.onlineRepo.Heartbeat(ctx, userID)
}

func (s *conversationService) IsOnline(ctx context.Context, userID uint64) (bool, error) {
	return s.onlineRepo.IsOnline(ctx, userID)
}
