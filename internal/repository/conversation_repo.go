package repository

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"forum/internal/model"
)

type ConversationRepository interface {
	// GetOrCreate 按 (user1_id, user2_id) 获取或创建会话，要求入参已规范化
	GetOrCreate(ctx context.Context, user1ID, user2ID uint64) (*model.Conversation, error)
	GetByID(ctx context.Context, id uint64) (*model.Conversation, error)
	ListByUser(ctx context.Context, userID uint64, page, size int) ([]*model.Conversation, int64, error)
	UpdateLastMessageAt(ctx context.Context, tx *gorm.DB, id uint64, t time.Time) error

	CreateMessage(ctx context.Context, tx *gorm.DB, m *model.Message) error
	ListMessages(ctx context.Context, conversationID uint64, page, size int) ([]*model.Message, int64, error)
	// GetMessageByID 按 id 查询单条消息（撤回时用）
	GetMessageByID(ctx context.Context, id uint64) (*model.Message, error)
	// RecallMessage 将消息标记为已撤回（设置 recalled_at = now）。
	// 仅当消息此前未撤回时生效，返回 true 表示本次实际撤回（并发撤回只有一次成功）。
	RecallMessage(ctx context.Context, tx *gorm.DB, id uint64, now time.Time) (bool, error)
	// GetLastMessages 批量获取多个会话的最后一条消息，返回 map[conversationID]*Message
	GetLastMessages(ctx context.Context, conversationIDs []uint64) (map[uint64]*model.Message, error)
	// MarkMessagesRead 将会话中对方发的未读消息标记已读，返回受影响行数
	MarkMessagesRead(ctx context.Context, tx *gorm.DB, conversationID, receiverID uint64, t time.Time) (int64, error)
	// CountUnreadByUser 从 MySQL 重算用户在各会话的未读数 map[conversationID]int64
	CountUnreadByUser(ctx context.Context, userID uint64) (map[uint64]int64, error)
}

type conversationRepository struct {
	db *gorm.DB
}

func NewConversationRepository(db *gorm.DB) ConversationRepository {
	return &conversationRepository{db: db}
}

// GetOrCreate 依赖联合唯一索引 + INSERT IGNORE 实现并发安全：
// 先尝试插入，若已存在（冲突）再按唯一键查询，避免 FirstOrCreate 并发下返回重复键错误。
func (r *conversationRepository) GetOrCreate(ctx context.Context, user1ID, user2ID uint64) (*model.Conversation, error) {
	c := model.Conversation{User1ID: user1ID, User2ID: user2ID, LastMessageAt: time.Now()}
	if err := r.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&c).Error; err != nil {
		return nil, err
	}
	if c.ID != 0 {
		return &c, nil
	}
	// 冲突：已有会话，查询返回（不覆盖原 last_message_at）
	if err := r.db.WithContext(ctx).
		Where("user1_id = ? AND user2_id = ?", user1ID, user2ID).
		First(&c).Error; err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *conversationRepository) GetByID(ctx context.Context, id uint64) (*model.Conversation, error) {
	var c model.Conversation
	if err := r.db.WithContext(ctx).First(&c, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &c, nil
}

func (r *conversationRepository) ListByUser(ctx context.Context, userID uint64, page, size int) ([]*model.Conversation, int64, error) {
	var list []*model.Conversation
	var total int64
	q := r.db.WithContext(ctx).Model(&model.Conversation{}).
		Where("(user1_id = ? OR user2_id = ?)", userID, userID)
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := q.Order("last_message_at DESC, id DESC").
		Offset((page - 1) * size).Limit(size).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *conversationRepository) UpdateLastMessageAt(ctx context.Context, tx *gorm.DB, id uint64, t time.Time) error {
	db := r.db
	if tx != nil {
		db = tx
	}
	return db.WithContext(ctx).Model(&model.Conversation{}).Where("id = ?", id).
		Update("last_message_at", t).Error
}

func (r *conversationRepository) CreateMessage(ctx context.Context, tx *gorm.DB, m *model.Message) error {
	db := r.db
	if tx != nil {
		db = tx
	}
	return db.WithContext(ctx).Create(m).Error
}

func (r *conversationRepository) ListMessages(ctx context.Context, conversationID uint64, page, size int) ([]*model.Message, int64, error) {
	var list []*model.Message
	var total int64
	q := r.db.WithContext(ctx).Model(&model.Message{}).Where("conversation_id = ?", conversationID)
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	// page=1 返回最新一页；页内仍按时间正序，方便前端直接渲染。
	// created_at 相同时（同秒/同毫秒）用 id 兜底，保证分页稳定。
	if err := q.Order("created_at DESC, id DESC").
		Offset((page - 1) * size).Limit(size).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	for i, j := 0, len(list)-1; i < j; i, j = i+1, j-1 {
		list[i], list[j] = list[j], list[i]
	}
	return list, total, nil
}

func (r *conversationRepository) GetMessageByID(ctx context.Context, id uint64) (*model.Message, error) {
	var m model.Message
	if err := r.db.WithContext(ctx).First(&m, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &m, nil
}

func (r *conversationRepository) RecallMessage(ctx context.Context, tx *gorm.DB, id uint64, now time.Time) (bool, error) {
	db := r.db
	if tx != nil {
		db = tx
	}
	res := db.WithContext(ctx).Model(&model.Message{}).
		Where("id = ? AND recalled_at IS NULL", id).
		Update("recalled_at", now)
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}

// GetLastMessages 批量获取多个会话的最后一条消息（按 id 最大）。
// 返回 map[conversationID]*Message，无消息的会话不在 map 中。
func (r *conversationRepository) GetLastMessages(ctx context.Context, conversationIDs []uint64) (map[uint64]*model.Message, error) {
	m := make(map[uint64]*model.Message, len(conversationIDs))
	if len(conversationIDs) == 0 {
		return m, nil
	}
	var list []*model.Message
	err := r.db.WithContext(ctx).
		Raw(`SELECT m.* FROM messages m
		     INNER JOIN (
		         SELECT conversation_id, MAX(id) AS max_id
		         FROM messages
		         WHERE conversation_id IN (?)
		         GROUP BY conversation_id
		     ) latest ON m.id = latest.max_id`, conversationIDs).
		Scan(&list).Error
	if err != nil {
		return nil, err
	}
	for _, msg := range list {
		m[msg.ConversationID] = msg
	}
	return m, nil
}

func (r *conversationRepository) MarkMessagesRead(ctx context.Context, tx *gorm.DB, conversationID, receiverID uint64, t time.Time) (int64, error) {
	db := r.db
	if tx != nil {
		db = tx
	}
	res := db.WithContext(ctx).Model(&model.Message{}).
		Where("conversation_id = ? AND sender_id != ? AND read_at IS NULL", conversationID, receiverID).
		Update("read_at", t)
	return res.RowsAffected, res.Error
}

// CountUnreadByUser 关联 conversations 表过滤会话成员身份，仅统计该用户作为接收方的未读
func (r *conversationRepository) CountUnreadByUser(ctx context.Context, userID uint64) (map[uint64]int64, error) {
	type row struct {
		ConversationID uint64 `gorm:"column:conversation_id"`
		Cnt            int64  `gorm:"column:cnt"`
	}
	var rows []row
	err := r.db.WithContext(ctx).Model(&model.Message{}).
		Select("messages.conversation_id AS conversation_id, COUNT(*) AS cnt").
		Joins("JOIN conversations ON conversations.id = messages.conversation_id").
		Where("messages.sender_id != ? AND messages.read_at IS NULL", userID).
		Where("(conversations.user1_id = ? OR conversations.user2_id = ?)", userID, userID).
		Group("messages.conversation_id").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	m := make(map[uint64]int64, len(rows))
	for _, rw := range rows {
		m[rw.ConversationID] = rw.Cnt
	}
	return m, nil
}
