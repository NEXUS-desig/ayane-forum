package repository

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"forum/internal/model"
)

type ChatGroupRepository interface {
	// 群
	CreateGroup(ctx context.Context, tx *gorm.DB, g *model.ChatGroup) error
	GetGroup(ctx context.Context, id uint64) (*model.ChatGroup, error)
	UpdateGroup(ctx context.Context, tx *gorm.DB, id uint64, name string, announcement *string) error
	UpdateGroupLastMessageAt(ctx context.Context, tx *gorm.DB, id uint64, t time.Time) error
	IncrementMemberCount(ctx context.Context, tx *gorm.DB, id uint64, delta int) error
	DeleteGroup(ctx context.Context, tx *gorm.DB, id uint64) error
	// 成员
	AddMember(ctx context.Context, tx *gorm.DB, m *model.ChatGroupMember) error
	GetMember(ctx context.Context, groupID, userID uint64) (*model.ChatGroupMember, error)
	ListMembers(ctx context.Context, groupID uint64, page, size int) ([]*model.ChatGroupMember, int64, error)
	ListMemberUserIDs(ctx context.Context, groupID uint64) ([]uint64, error)
	DeleteMember(ctx context.Context, tx *gorm.DB, groupID, userID uint64) error
	DeleteMembersByGroup(ctx context.Context, tx *gorm.DB, groupID uint64) error
	// 消息
	CreateMessage(ctx context.Context, tx *gorm.DB, m *model.ChatGroupMessage) error
	ListMessages(ctx context.Context, groupID uint64, page, size int) ([]*model.ChatGroupMessage, int64, error)
	CountMessages(ctx context.Context, groupID uint64) (int64, error)
	DeleteMessagesByGroup(ctx context.Context, tx *gorm.DB, groupID uint64) error
	// 我的群
	ListGroupsByUser(ctx context.Context, userID uint64, page, size int) ([]*model.ChatGroup, int64, error)
}

type chatGroupRepository struct {
	db *gorm.DB
}

func NewChatGroupRepository(db *gorm.DB) ChatGroupRepository {
	return &chatGroupRepository{db: db}
}

// txDB 选取事务连接：tx 非空用 tx，否则用 repo 自身 db
func (r *chatGroupRepository) txDB(tx *gorm.DB) *gorm.DB {
	if tx != nil {
		return tx
	}
	return r.db
}

// ---------------- 群 ----------------

func (r *chatGroupRepository) CreateGroup(ctx context.Context, tx *gorm.DB, g *model.ChatGroup) error {
	return r.txDB(tx).WithContext(ctx).Create(g).Error
}

func (r *chatGroupRepository) GetGroup(ctx context.Context, id uint64) (*model.ChatGroup, error) {
	var g model.ChatGroup
	if err := r.db.WithContext(ctx).First(&g, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &g, nil
}

// UpdateGroup 更新群名与公告；announcement 为 nil 时写 NULL
func (r *chatGroupRepository) UpdateGroup(ctx context.Context, tx *gorm.DB, id uint64, name string, announcement *string) error {
	updates := map[string]interface{}{
		"name":         name,
		"announcement": announcement,
	}
	return r.txDB(tx).WithContext(ctx).Model(&model.ChatGroup{}).Where("id = ?", id).Updates(updates).Error
}

func (r *chatGroupRepository) UpdateGroupLastMessageAt(ctx context.Context, tx *gorm.DB, id uint64, t time.Time) error {
	return r.txDB(tx).WithContext(ctx).Model(&model.ChatGroup{}).Where("id = ?", id).
		UpdateColumn("last_message_at", t).Error
}

func (r *chatGroupRepository) IncrementMemberCount(ctx context.Context, tx *gorm.DB, id uint64, delta int) error {
	return r.txDB(tx).WithContext(ctx).Model(&model.ChatGroup{}).Where("id = ?", id).
		UpdateColumn("member_count", gorm.Expr("member_count + ?", delta)).Error
}

func (r *chatGroupRepository) DeleteGroup(ctx context.Context, tx *gorm.DB, id uint64) error {
	return r.txDB(tx).WithContext(ctx).Where("id = ?", id).Delete(&model.ChatGroup{}).Error
}

// ---------------- 成员 ----------------

func (r *chatGroupRepository) AddMember(ctx context.Context, tx *gorm.DB, m *model.ChatGroupMember) error {
	return r.txDB(tx).WithContext(ctx).Create(m).Error
}

func (r *chatGroupRepository) GetMember(ctx context.Context, groupID, userID uint64) (*model.ChatGroupMember, error) {
	var m model.ChatGroupMember
	err := r.db.WithContext(ctx).
		Where("group_id = ? AND user_id = ?", groupID, userID).First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &m, nil
}

func (r *chatGroupRepository) ListMembers(ctx context.Context, groupID uint64, page, size int) ([]*model.ChatGroupMember, int64, error) {
	var list []*model.ChatGroupMember
	var total int64
	q := r.db.WithContext(ctx).Model(&model.ChatGroupMember{}).Where("group_id = ?", groupID)
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	// 群主在前、管理员次之、普通成员最后；同级按入群时间先后
	if err := q.Order("role DESC, joined_at ASC").
		Offset((page - 1) * size).Limit(size).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *chatGroupRepository) ListMemberUserIDs(ctx context.Context, groupID uint64) ([]uint64, error) {
	var ids []uint64
	if err := r.db.WithContext(ctx).Model(&model.ChatGroupMember{}).
		Where("group_id = ?", groupID).Pluck("user_id", &ids).Error; err != nil {
		return nil, err
	}
	return ids, nil
}

func (r *chatGroupRepository) DeleteMember(ctx context.Context, tx *gorm.DB, groupID, userID uint64) error {
	return r.txDB(tx).WithContext(ctx).
		Where("group_id = ? AND user_id = ?", groupID, userID).
		Delete(&model.ChatGroupMember{}).Error
}

func (r *chatGroupRepository) DeleteMembersByGroup(ctx context.Context, tx *gorm.DB, groupID uint64) error {
	return r.txDB(tx).WithContext(ctx).
		Where("group_id = ?", groupID).Delete(&model.ChatGroupMember{}).Error
}

// ---------------- 消息 ----------------

func (r *chatGroupRepository) CreateMessage(ctx context.Context, tx *gorm.DB, m *model.ChatGroupMessage) error {
	return r.txDB(tx).WithContext(ctx).Create(m).Error
}

func (r *chatGroupRepository) ListMessages(ctx context.Context, groupID uint64, page, size int) ([]*model.ChatGroupMessage, int64, error) {
	var list []*model.ChatGroupMessage
	var total int64
	q := r.db.WithContext(ctx).Model(&model.ChatGroupMessage{}).Where("group_id = ?", groupID)
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	// 旧→新分页，列表最后一条为最新
	if err := q.Order("created_at ASC").
		Offset((page - 1) * size).Limit(size).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *chatGroupRepository) CountMessages(ctx context.Context, groupID uint64) (int64, error) {
	var n int64
	if err := r.db.WithContext(ctx).Model(&model.ChatGroupMessage{}).
		Where("group_id = ?", groupID).Count(&n).Error; err != nil {
		return 0, err
	}
	return n, nil
}

func (r *chatGroupRepository) DeleteMessagesByGroup(ctx context.Context, tx *gorm.DB, groupID uint64) error {
	return r.txDB(tx).WithContext(ctx).
		Where("group_id = ?", groupID).Delete(&model.ChatGroupMessage{}).Error
}

// ---------------- 我的群 ----------------

// ListGroupsByUser 通过 JOIN chat_group_members 查询用户加入的群，按 last_message_at DESC 排序
func (r *chatGroupRepository) ListGroupsByUser(ctx context.Context, userID uint64, page, size int) ([]*model.ChatGroup, int64, error) {
	var list []*model.ChatGroup
	var total int64
	q := r.db.WithContext(ctx).Model(&model.ChatGroup{}).
		Joins("JOIN chat_group_members ON chat_group_members.group_id = chat_groups.id").
		Where("chat_group_members.user_id = ?", userID)
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := q.Order("chat_groups.last_message_at DESC").
		Offset((page - 1) * size).Limit(size).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}
