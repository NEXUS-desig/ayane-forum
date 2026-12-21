package service

import (
	"context"
	"log/slog"
	"time"
	"unicode/utf8"

	"gorm.io/gorm"

	"forum/internal/middleware"
	"forum/internal/model"
	"forum/internal/repository"
	apperr "forum/pkg/errors"
)

type ChatGroupService interface {
	CreateGroup(ctx context.Context, ownerID uint64, name, avatarColor string, description ...*string) (*model.ChatGroup, error)
	UpdateGroup(ctx context.Context, operatorID, groupID uint64, name, announcement string) error
	DisbandGroup(ctx context.Context, operatorID, groupID uint64) error
	AddMember(ctx context.Context, operatorID, groupID, userID uint64) error
	KickMember(ctx context.Context, operatorID, groupID, userID uint64) error
	// ListMembers 仅群成员可查看成员列表
	ListMembers(ctx context.Context, viewerID, groupID uint64, page, size int) ([]*model.User, int64, error)
	SendMessage(ctx context.Context, senderID, groupID uint64, content string) (*model.ChatGroupMessage, error)
	ListMessages(ctx context.Context, userID, groupID uint64, page, size int) ([]*model.ChatGroupMessage, int64, error)
	// RecallMessage 撤回群消息。普通成员仅能撤回自己 2 分钟内的消息；群主/管理员可撤回任何消息。
	RecallMessage(ctx context.Context, userID, groupID, messageID uint64) error
	ListMyGroups(ctx context.Context, userID uint64, page, size int) ([]*model.ChatGroup, int64, error)
	GetUnreadCounts(ctx context.Context, userID uint64) (map[uint64]int64, error)
	// SetAudit 注入审计服务（可选依赖，未注入则不记录审计）
	SetAudit(audit AuditService)
}

type chatGroupService struct {
	db         *gorm.DB
	groupRepo  repository.ChatGroupRepository
	onlineRepo repository.OnlineRepository
	userRepo   repository.UserRepository
	logger     *slog.Logger
	audit      AuditService
}

func NewChatGroupService(
	db *gorm.DB,
	groupRepo repository.ChatGroupRepository,
	onlineRepo repository.OnlineRepository,
	userRepo repository.UserRepository,
) ChatGroupService {
	return &chatGroupService{
		db:         db,
		groupRepo:  groupRepo,
		onlineRepo: onlineRepo,
		userRepo:   userRepo,
		logger:     slog.Default(),
	}
}

// SetAudit 注入审计服务
func (s *chatGroupService) SetAudit(audit AuditService) {
	s.audit = audit
}

// CreateGroup 创建群，群主自动以 role=2 入群，member_count=1
func (s *chatGroupService) CreateGroup(ctx context.Context, ownerID uint64, name, avatarColor string, description ...*string) (*model.ChatGroup, error) {
	if name == "" {
		return nil, apperr.ErrBadRequest
	}
	if utf8.RuneCountInString(name) > 50 {
		return nil, apperr.New(40001, 400, "群名称过长（最多 50 字）")
	}
	if !isValidHexColor(avatarColor) {
		return nil, apperr.New(40001, 400, "头像颜色格式错误，需为 #RRGGBB")
	}
	now := time.Now()
	g := &model.ChatGroup{
		Name:          name,
		OwnerID:       ownerID,
		AvatarColor:   avatarColor,
		MemberCount:   1,
		LastMessageAt: now,
	}
	if len(description) > 0 && description[0] != nil && *description[0] != "" {
		if utf8.RuneCountInString(*description[0]) > 200 {
			return nil, apperr.New(40001, 400, "群公告过长（最多 200 字）")
		}
		g.Announcement = description[0]
	}
	err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := s.groupRepo.CreateGroup(ctx, tx, g); err != nil {
			return err
		}
		owner := &model.ChatGroupMember{
			GroupID:  g.ID,
			UserID:   ownerID,
			Role:     model.GroupRoleOwner,
			JoinedAt: now,
		}
		return s.groupRepo.AddMember(ctx, tx, owner)
	})
	if err != nil {
		s.logger.Error("create group tx failed", "error", err)
		return nil, apperr.ErrInternal
	}
	// 群主未读初始化为 0（新建群无历史消息）
	if err := s.onlineRepo.InitGroupUnread(ctx, ownerID, g.ID, 0); err != nil {
		s.logger.Warn("init owner group unread failed", "error", err, "group_id", g.ID)
	}
	return g, nil
}

// UpdateGroup 群主或管理员可改群名与公告；announcement 为空字符串则清空公告
func (s *chatGroupService) UpdateGroup(ctx context.Context, operatorID, groupID uint64, name, announcement string) error {
	if name == "" {
		return apperr.ErrBadRequest
	}
	if utf8.RuneCountInString(name) > 50 {
		return apperr.New(40001, 400, "群名称过长（最多 50 字）")
	}
	if utf8.RuneCountInString(announcement) > 200 {
		return apperr.New(40001, 400, "群公告过长（最多 200 字）")
	}
	if err := s.assertAdmin(ctx, groupID, operatorID); err != nil {
		return err
	}
	var ann *string
	if announcement != "" {
		ann = &announcement
	}
	if err := s.groupRepo.UpdateGroup(ctx, nil, groupID, name, ann); err != nil {
		s.logger.Error("update group failed", "error", err)
		return apperr.ErrInternal
	}
	return nil
}

// DisbandGroup 仅群主可解散；事务内删消息→删成员→删群，事务外清理 Redis
func (s *chatGroupService) DisbandGroup(ctx context.Context, operatorID, groupID uint64) error {
	if err := s.assertOwner(ctx, groupID, operatorID); err != nil {
		return err
	}
	// 取群快照用于审计
	g, err := s.groupRepo.GetGroup(ctx, groupID)
	if err != nil {
		s.logger.Error("get group for disband failed", "error", err)
		return apperr.ErrInternal
	}
	if g == nil {
		return apperr.ErrNotFound
	}
	memberIDs, err := s.groupRepo.ListMemberUserIDs(ctx, groupID)
	if err != nil {
		s.logger.Error("list members for disband failed", "error", err)
		return apperr.ErrInternal
	}
	err = s.db.Transaction(func(tx *gorm.DB) error {
		if err := s.groupRepo.DeleteMessagesByGroup(ctx, tx, groupID); err != nil {
			return err
		}
		if err := s.groupRepo.DeleteMembersByGroup(ctx, tx, groupID); err != nil {
			return err
		}
		return s.groupRepo.DeleteGroup(ctx, tx, groupID)
	})
	if err != nil {
		s.logger.Error("disband group tx failed", "error", err)
		return apperr.ErrInternal
	}
	for _, uid := range memberIDs {
		if err := s.onlineRepo.ClearGroupUnread(ctx, uid, groupID); err != nil {
			s.logger.Warn("clear group unread failed", "error", err, "user_id", uid)
		}
	}
	// 落审计：detail 记录被解散群快照
	if s.audit != nil {
		s.audit.LogAsync(
			operatorID,
			model.AuditActionGroupDisband,
			model.AuditTargetGroup,
			groupID,
			toJSON(g),
			middleware.ClientIP(ctx),
		)
	}
	return nil
}

// AddMember 群主/管理员可加人；入群时未读初始化为当前群消息总数
func (s *chatGroupService) AddMember(ctx context.Context, operatorID, groupID, userID uint64) error {
	if err := s.assertAdmin(ctx, groupID, operatorID); err != nil {
		return err
	}
	// 校验被邀请用户存在，避免把不存在的用户写入成员表
	if s.userRepo != nil {
		target, err := s.userRepo.GetByID(ctx, userID)
		if err != nil {
			s.logger.Error("get target user failed", "error", err, "user_id", userID)
			return apperr.ErrInternal
		}
		if target == nil {
			return apperr.New(40401, 404, "用户不存在")
		}
	}
	exist, err := s.groupRepo.GetMember(ctx, groupID, userID)
	if err != nil {
		s.logger.Error("get member failed", "error", err)
		return apperr.ErrInternal
	}
	if exist != nil {
		return apperr.ErrConflict
	}
	msgCount, err := s.groupRepo.CountMessages(ctx, groupID)
	if err != nil {
		s.logger.Error("count messages failed", "error", err)
		return apperr.ErrInternal
	}
	m := &model.ChatGroupMember{
		GroupID:  groupID,
		UserID:   userID,
		Role:     model.GroupRoleMember,
		JoinedAt: time.Now(),
	}
	err = s.db.Transaction(func(tx *gorm.DB) error {
		if err := s.groupRepo.AddMember(ctx, tx, m); err != nil {
			return err
		}
		return s.groupRepo.IncrementMemberCount(ctx, tx, groupID, 1)
	})
	if err != nil {
		// 并发重复添加：唯一索引冲突时返回 409 而非 500
		if exist, e := s.groupRepo.GetMember(ctx, groupID, userID); e == nil && exist != nil {
			return apperr.ErrConflict
		}
		s.logger.Error("add member tx failed", "error", err)
		return apperr.ErrInternal
	}
	if err := s.onlineRepo.InitGroupUnread(ctx, userID, groupID, msgCount); err != nil {
		s.logger.Warn("init group unread failed", "error", err, "user_id", userID)
	}
	return nil
}

// KickMember 群主/管理员可踢普通成员；不能踢同级或上级
func (s *chatGroupService) KickMember(ctx context.Context, operatorID, groupID, userID uint64) error {
	operator, err := s.groupRepo.GetMember(ctx, groupID, operatorID)
	if err != nil {
		s.logger.Error("get operator member failed", "error", err)
		return apperr.ErrInternal
	}
	if operator == nil || operator.Role < model.GroupRoleAdmin {
		return apperr.ErrForbidden
	}
	target, err := s.groupRepo.GetMember(ctx, groupID, userID)
	if err != nil {
		s.logger.Error("get target member failed", "error", err)
		return apperr.ErrInternal
	}
	if target == nil {
		return apperr.ErrNotFound
	}
	if target.Role >= operator.Role {
		return apperr.New(40301, 403, "不能踢同级或上级成员")
	}
	err = s.db.Transaction(func(tx *gorm.DB) error {
		if err := s.groupRepo.DeleteMember(ctx, tx, groupID, userID); err != nil {
			return err
		}
		return s.groupRepo.IncrementMemberCount(ctx, tx, groupID, -1)
	})
	if err != nil {
		s.logger.Error("kick member tx failed", "error", err)
		return apperr.ErrInternal
	}
	if err := s.onlineRepo.ClearGroupUnread(ctx, userID, groupID); err != nil {
		s.logger.Warn("clear kicked user unread failed", "error", err)
	}
	// 落审计：detail 记录被踢成员 ID 与群 ID
	if s.audit != nil {
		s.audit.LogAsync(
			operatorID,
			model.AuditActionGroupKick,
			model.AuditTargetGroup,
			groupID,
			toJSON(map[string]interface{}{
				"member_id": userID,
				"group_id":  groupID,
			}),
			middleware.ClientIP(ctx),
		)
	}
	return nil
}

func (s *chatGroupService) ListMembers(ctx context.Context, viewerID, groupID uint64, page, size int) ([]*model.User, int64, error) {
	if page < 1 {
		page = 1
	}
	if size <= 0 || size > 100 {
		size = 20
	}
	// 仅群成员可查看成员列表，避免任意登录用户枚举群成员
	m, err := s.groupRepo.GetMember(ctx, groupID, viewerID)
	if err != nil {
		s.logger.Error("get member for list members failed", "error", err)
		return nil, 0, apperr.ErrInternal
	}
	if m == nil {
		return nil, 0, apperr.ErrForbidden
	}
	return s.groupRepo.ListMemberUsers(ctx, groupID, page, size)
}

// SendMessage 校验发送者是成员；事务内写消息+更新 last_message_at；事务外对所有其他成员未读 +1
func (s *chatGroupService) SendMessage(ctx context.Context, senderID, groupID uint64, content string) (*model.ChatGroupMessage, error) {
	if content == "" {
		return nil, apperr.ErrBadRequest
	}
	if utf8.RuneCountInString(content) > maxMessageRunes {
		return nil, apperr.New(40001, 400, "消息内容过长（最多 5000 字）")
	}
	m, err := s.groupRepo.GetMember(ctx, groupID, senderID)
	if err != nil {
		s.logger.Error("get sender member failed", "error", err)
		return nil, apperr.ErrInternal
	}
	if m == nil {
		return nil, apperr.ErrForbidden
	}
	now := time.Now()
	msg := &model.ChatGroupMessage{
		GroupID:  groupID,
		SenderID: senderID,
		Content:  content,
	}
	err = s.db.Transaction(func(tx *gorm.DB) error {
		if err := s.groupRepo.CreateMessage(ctx, tx, msg); err != nil {
			return err
		}
		return s.groupRepo.UpdateGroupLastMessageAt(ctx, tx, groupID, now)
	})
	if err != nil {
		s.logger.Error("send group message tx failed", "error", err)
		return nil, apperr.ErrInternal
	}
	// 对所有其他成员未读 +1，发送者自身不加
	memberIDs, err := s.groupRepo.ListMemberUserIDs(ctx, groupID)
	if err != nil {
		s.logger.Warn("list member ids for unread incr failed", "error", err)
		return msg, nil
	}
	for _, uid := range memberIDs {
		if uid == senderID {
			continue
		}
		if err := s.onlineRepo.IncrGroupUnread(ctx, uid, groupID); err != nil {
			s.logger.Warn("incr group unread failed", "error", err, "user_id", uid)
		}
	}
	return msg, nil
}

// ListMessages 校验是成员；拉取后更新已读位置并重置该用户未读；富化 sender 信息
func (s *chatGroupService) ListMessages(ctx context.Context, userID, groupID uint64, page, size int) ([]*model.ChatGroupMessage, int64, error) {
	if page < 1 {
		page = 1
	}
	if size <= 0 || size > 100 {
		size = 20
	}
	m, err := s.groupRepo.GetMember(ctx, groupID, userID)
	if err != nil {
		s.logger.Error("get member failed", "error", err)
		return nil, 0, apperr.ErrInternal
	}
	if m == nil {
		return nil, 0, apperr.ErrForbidden
	}
	list, total, err := s.groupRepo.ListMessages(ctx, groupID, page, size)
	if err != nil {
		s.logger.Error("list messages failed", "error", err)
		return nil, 0, apperr.ErrInternal
	}
	// 仅第一页（最新消息页）按 created_at ASC 的最后一条更新已读位置并清未读；
	// 翻历史页（page > 1）不能把已读位置回退或清空未读。
	if page == 1 && len(list) > 0 {
		lastID := list[len(list)-1].ID
		if err := s.onlineRepo.SetGroupRead(ctx, userID, groupID, lastID); err != nil {
			s.logger.Warn("set group read failed", "error", err)
		}
		if err := s.onlineRepo.ResetGroupUnread(ctx, userID, groupID); err != nil {
			s.logger.Warn("reset group unread failed", "error", err)
		}
	}
	// 清空已撤回消息的内容（前端据 recalled_at 判断显示"已撤回"）
	for _, m := range list {
		if m.RecalledAt != nil {
			m.Content = ""
		}
	}
	// 富化 sender 信息
	if len(list) > 0 && s.userRepo != nil {
		senderIDs := make([]uint64, 0, len(list))
		seen := make(map[uint64]struct{})
		for _, msg := range list {
			if _, ok := seen[msg.SenderID]; !ok {
				seen[msg.SenderID] = struct{}{}
				senderIDs = append(senderIDs, msg.SenderID)
			}
		}
		userMap, err := s.userRepo.GetByIDs(ctx, senderIDs)
		if err != nil {
			s.logger.Warn("batch get senders failed", "error", err)
		} else {
			for _, msg := range list {
				if u, ok := userMap[msg.SenderID]; ok {
					msg.Sender = u
				}
			}
		}
	}
	return list, total, nil
}

// groupRecallTimeLimit 群消息撤回时间窗口（普通成员，2 分钟）
const groupRecallTimeLimit = 2 * time.Minute

// RecallMessage 撤回群消息。
// 普通成员：仅能撤回自己发送且在 2 分钟内的消息。
// 群主/管理员：可撤回群内任何消息，无时间限制。
func (s *chatGroupService) RecallMessage(ctx context.Context, userID, groupID, messageID uint64) error {
	// 校验操作者是群成员
	member, err := s.groupRepo.GetMember(ctx, groupID, userID)
	if err != nil {
		s.logger.Error("get member failed", "error", err)
		return apperr.ErrInternal
	}
	if member == nil {
		return apperr.ErrForbidden
	}
	isAdmin := member.Role >= model.GroupRoleAdmin

	// 查询消息
	msg, err := s.groupRepo.GetMessageByID(ctx, messageID)
	if err != nil {
		s.logger.Error("get message failed", "error", err)
		return apperr.ErrInternal
	}
	if msg == nil || msg.GroupID != groupID {
		return apperr.ErrNotFound
	}
	if msg.RecalledAt != nil {
		return apperr.New(40009, 400, "该消息已撤回")
	}

	// 权限分支：非管理员只能撤回自己的 2 分钟内消息
	if !isAdmin {
		if msg.SenderID != userID {
			return apperr.ErrForbidden
		}
		if time.Since(msg.CreatedAt) > groupRecallTimeLimit {
			return apperr.New(40010, 400, "超过 2 分钟，无法撤回")
		}
	}

	now := time.Now()
	ok, err := s.groupRepo.RecallMessage(ctx, nil, messageID, now)
	if err != nil {
		s.logger.Error("recall group message failed", "error", err)
		return apperr.ErrInternal
	}
	if !ok {
		return apperr.New(40009, 400, "该消息已撤回")
	}
	return nil
}

func (s *chatGroupService) ListMyGroups(ctx context.Context, userID uint64, page, size int) ([]*model.ChatGroup, int64, error) {
	if page < 1 {
		page = 1
	}
	if size <= 0 || size > 100 {
		size = 20
	}
	list, total, err := s.groupRepo.ListGroupsByUser(ctx, userID, page, size)
	if err != nil {
		return nil, 0, err
	}
	if len(list) == 0 {
		return list, total, nil
	}

	// 批量获取最后消息
	groupIDs := make([]uint64, 0, len(list))
	for _, g := range list {
		groupIDs = append(groupIDs, g.ID)
	}
	lastMsgs, err := s.groupRepo.GetLastMessages(ctx, groupIDs)
	if err != nil {
		s.logger.Warn("get group last messages failed", "error", err)
	}

	// 从 Redis 获取未读数
	unreadMap, err := s.onlineRepo.GetAllGroupUnread(ctx, userID)
	if err != nil {
		s.logger.Warn("get group unread counts failed", "error", err)
		unreadMap = map[uint64]int64{}
	}

	// 收集 sender ID 批量查询
	userIDSet := make(map[uint64]struct{})
	for _, m := range lastMsgs {
		userIDSet[m.SenderID] = struct{}{}
	}
	userIDs := make([]uint64, 0, len(userIDSet))
	for id := range userIDSet {
		userIDs = append(userIDs, id)
	}
	userMap := map[uint64]*model.User{}
	if len(userIDs) > 0 && s.userRepo != nil {
		um, err := s.userRepo.GetByIDs(ctx, userIDs)
		if err != nil {
			s.logger.Warn("batch get group msg senders failed", "error", err)
		} else {
			userMap = um
		}
	}

	// 填充富字段（已撤回消息不泄露原文）
	for _, g := range list {
		g.UnreadCount = int(unreadMap[g.ID])
		if m, ok := lastMsgs[g.ID]; ok {
			if m.RecalledAt != nil {
				m.Content = ""
			}
			if u, ok := userMap[m.SenderID]; ok {
				m.Sender = u
			}
			g.LastMessage = m
		}
	}

	return list, total, nil
}

func (s *chatGroupService) GetUnreadCounts(ctx context.Context, userID uint64) (map[uint64]int64, error) {
	return s.onlineRepo.GetAllGroupUnread(ctx, userID)
}

// ---------------- 权限校验 ----------------

// assertAdmin 校验 operator 是群成员且角色 >= 管理员
func (s *chatGroupService) assertAdmin(ctx context.Context, groupID, userID uint64) error {
	m, err := s.groupRepo.GetMember(ctx, groupID, userID)
	if err != nil {
		s.logger.Error("get member for authz failed", "error", err)
		return apperr.ErrInternal
	}
	if m == nil || m.Role < model.GroupRoleAdmin {
		return apperr.ErrForbidden
	}
	return nil
}

// assertOwner 校验 operator 是群主
func (s *chatGroupService) assertOwner(ctx context.Context, groupID, userID uint64) error {
	m, err := s.groupRepo.GetMember(ctx, groupID, userID)
	if err != nil {
		s.logger.Error("get member for authz failed", "error", err)
		return apperr.ErrInternal
	}
	if m == nil || m.Role != model.GroupRoleOwner {
		return apperr.ErrForbidden
	}
	return nil
}

// isValidHexColor 校验 #RRGGBB 格式
func isValidHexColor(s string) bool {
	if len(s) != 7 || s[0] != '#' {
		return false
	}
	for i := 1; i < 7; i++ {
		c := s[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}
