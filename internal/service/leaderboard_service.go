package service

import (
	"context"
	"sort"
	"time"

	"forum/internal/repository"
	apperr "forum/pkg/errors"
)

// LeaderboardUser 排行榜中的用户简要信息
type LeaderboardUser struct {
	ID          uint64 `json:"id"`
	Username    string `json:"username"`
	Nickname    string `json:"nickname"`
	Avatar      string `json:"avatar"`
	AvatarColor string `json:"avatar_color"`
	Level       int    `json:"level"`
}

// LeaderboardItem 排行榜条目
type LeaderboardItem struct {
	Rank        int             `json:"rank"`
	User        LeaderboardUser `json:"user"`
	Exp         int             `json:"exp"`
	Posts       int             `json:"posts"`
	Comments    int             `json:"comments"`
	CheckinDays int             `json:"checkin_days"`
}

// LeaderboardResult 排行榜结果
type LeaderboardResult struct {
	Period string            `json:"period"`
	Items  []LeaderboardItem `json:"items"`
}

// LeaderboardService 排行榜服务
type LeaderboardService interface {
	Get(ctx context.Context, period string, limit int) (*LeaderboardResult, error)
}

type leaderboardService struct {
	expRepo     repository.ExpRepository
	postRepo    repository.PostRepository
	commentRepo repository.CommentRepository
	checkinRepo repository.CheckinRepository
	userRepo    repository.UserRepository
	now         func() time.Time
}

// NewLeaderboardService 创建排行榜服务
func NewLeaderboardService(
	expRepo repository.ExpRepository,
	postRepo repository.PostRepository,
	commentRepo repository.CommentRepository,
	checkinRepo repository.CheckinRepository,
	userRepo repository.UserRepository,
) LeaderboardService {
	return &leaderboardService{
		expRepo:     expRepo,
		postRepo:    postRepo,
		commentRepo: commentRepo,
		checkinRepo: checkinRepo,
		userRepo:    userRepo,
		now:         time.Now,
	}
}

// Get 按时间段（week 最近 7 天 / month 最近 30 天 / all 全部）统计经验排行榜。
func (s *leaderboardService) Get(ctx context.Context, period string, limit int) (*LeaderboardResult, error) {
	if period == "" {
		period = "all"
	}
	if period != "week" && period != "month" && period != "all" {
		return nil, apperr.New(40003, 400, "period 仅支持 week/month/all")
	}
	if limit <= 0 {
		limit = 20
	}
	if limit > 50 {
		limit = 50
	}
	now := s.now()
	var (
		since     *time.Time
		sinceDate string
	)
	switch period {
	case "week":
		t := now.AddDate(0, 0, -7)
		since = &t
		sinceDate = beijingDate(now.AddDate(0, 0, -6))
	case "month":
		t := now.AddDate(0, 0, -30)
		since = &t
		sinceDate = beijingDate(now.AddDate(0, 0, -29))
	}

	expMap, err := s.expRepo.SumSince(ctx, since)
	if err != nil {
		return nil, apperr.ErrInternal
	}
	type expEntry struct {
		userID uint64
		exp    int
	}
	entries := make([]expEntry, 0, len(expMap))
	for uid, exp := range expMap {
		if exp <= 0 {
			continue
		}
		entries = append(entries, expEntry{userID: uid, exp: exp})
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].exp != entries[j].exp {
			return entries[i].exp > entries[j].exp
		}
		return entries[i].userID < entries[j].userID
	})
	if len(entries) > limit {
		entries = entries[:limit]
	}
	ids := make([]uint64, 0, len(entries))
	for _, e := range entries {
		ids = append(ids, e.userID)
	}
	items := make([]LeaderboardItem, 0, len(ids))
	if len(ids) == 0 {
		return &LeaderboardResult{Period: period, Items: items}, nil
	}

	postsMap := map[uint64]int{}
	commentsMap := map[uint64]int{}
	checkinMap := map[uint64]int{}
	var zero time.Time
	if since != nil {
		zero = *since
	}
	postsMap, err = s.postRepo.CountByUsersSince(ctx, ids, zero)
	if err != nil {
		return nil, apperr.ErrInternal
	}
	commentsMap, err = s.commentRepo.CountByUsersSince(ctx, ids, zero)
	if err != nil {
		return nil, apperr.ErrInternal
	}
	checkinMap, err = s.checkinRepo.CountByUsersSince(ctx, ids, sinceDate)
	if err != nil {
		return nil, apperr.ErrInternal
	}

	users, err := s.userRepo.GetByIDs(ctx, ids)
	if err != nil {
		return nil, apperr.ErrInternal
	}
	for _, e := range entries {
		u := users[e.userID]
		if u == nil {
			continue
		}
		items = append(items, LeaderboardItem{
			Rank: len(items) + 1,
			User: LeaderboardUser{
				ID:          u.ID,
				Username:    u.Username,
				Nickname:    u.Nickname,
				Avatar:      u.Avatar,
				AvatarColor: u.AvatarColor,
				Level:       u.Level,
			},
			Exp:         e.exp,
			Posts:       postsMap[e.userID],
			Comments:    commentsMap[e.userID],
			CheckinDays: checkinMap[e.userID],
		})
	}
	return &LeaderboardResult{Period: period, Items: items}, nil
}
