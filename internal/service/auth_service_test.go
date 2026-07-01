package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"

	"forum/internal/model"
	"forum/pkg/auth"
)

// stubUserRepo 实现 UserRepository，用于 service 单元测试
type stubUserRepo struct {
	users      map[uint64]*model.User
	byUsername map[string]*model.User
	createErr  error
}

func newStubRepo() *stubUserRepo {
	return &stubUserRepo{
		users:      make(map[uint64]*model.User),
		byUsername: make(map[string]*model.User),
	}
}

func (s *stubUserRepo) Create(ctx context.Context, tx *gorm.DB, user *model.User) error {
	if s.createErr != nil {
		return s.createErr
	}
	user.ID = uint64(len(s.users) + 1)
	s.users[user.ID] = user
	s.byUsername[user.Username] = user
	return nil
}

func (s *stubUserRepo) GetByID(ctx context.Context, id uint64) (*model.User, error) {
	u, ok := s.users[id]
	if !ok {
		return nil, nil
	}
	return u, nil
}

func (s *stubUserRepo) GetByUsername(ctx context.Context, username string) (*model.User, error) {
	u, ok := s.byUsername[username]
	if !ok {
		return nil, nil
	}
	return u, nil
}

func (s *stubUserRepo) UpdateProfile(ctx context.Context, id uint64, n, a, sig string) error { return nil }
func (s *stubUserRepo) UpdatePassword(ctx context.Context, id uint64, h string) error         { return nil }
func (s *stubUserRepo) UpdateRole(ctx context.Context, id uint64, role int8) error            { return nil }
func (s *stubUserRepo) IncrementCount(ctx context.Context, tx *gorm.DB, id uint64, field string, delta int) error {
	return nil
}

func TestRegister_Success(t *testing.T) {
	repo := newStubRepo()
	issuer := &auth.JWTIssuer{Secret: "s"}
	svc := NewAuthService(nil, repo, issuer)

	user, err := svc.Register(context.Background(), "alice", "pass123", "Alice")
	assert.NoError(t, err)
	assert.Equal(t, "alice", user.Username)
	assert.NotEqual(t, "pass123", user.PasswordHash)
	assert.Equal(t, model.RoleUser, user.Role)
}

func TestRegister_Duplicate(t *testing.T) {
	repo := newStubRepo()
	repo.byUsername["alice"] = &model.User{Username: "alice"}
	svc := NewAuthService(nil, repo, nil)

	_, err := svc.Register(context.Background(), "alice", "pass", "Alice")
	assert.Error(t, err)
}

func TestLogin_Success(t *testing.T) {
	repo := newStubRepo()
	hash, _ := auth.HashPassword("pass123")
	repo.byUsername["alice"] = &model.User{ID: 5, Username: "alice", PasswordHash: hash, Role: model.RoleUser}
	issuer := &auth.JWTIssuer{Secret: "s"}
	svc := NewAuthService(nil, repo, issuer)

	token, user, err := svc.Login(context.Background(), "alice", "pass123")
	assert.NoError(t, err)
	assert.NotEmpty(t, token)
	assert.Equal(t, uint64(5), user.ID)
}

func TestLogin_WrongPassword(t *testing.T) {
	repo := newStubRepo()
	hash, _ := auth.HashPassword("pass123")
	repo.byUsername["alice"] = &model.User{ID: 5, PasswordHash: hash}
	svc := NewAuthService(nil, repo, nil)

	_, _, err := svc.Login(context.Background(), "alice", "wrong")
	assert.Error(t, err)
}

func TestLogin_NotFound(t *testing.T) {
	repo := newStubRepo()
	svc := NewAuthService(nil, repo, nil)

	_, _, err := svc.Login(context.Background(), "nobody", "x")
	assert.Error(t, err)
}
