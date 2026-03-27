package service

import (
	"context"
	"errors"
	"testing"

	domainerrors "github.com/KOMKZ/go-yogan-domain-profile/errors"
	"github.com/KOMKZ/go-yogan-domain-profile/model"
	"github.com/KOMKZ/go-yogan-domain-profile/repository"
	"github.com/KOMKZ/go-yogan-framework/logger"
)

type mockProfileRepo struct {
	profiles map[uint]*model.Profile
}

func newMockProfileRepo() *mockProfileRepo {
	return &mockProfileRepo{profiles: map[uint]*model.Profile{}}
}

func (m *mockProfileRepo) FindByID(_ context.Context, id uint) (*model.Profile, error) {
	if p, ok := m.profiles[id]; ok {
		copy := *p
		return &copy, nil
	}
	return nil, nil
}

func (m *mockProfileRepo) FindByEmail(_ context.Context, email string) (*model.Profile, error) {
	for _, p := range m.profiles {
		if p.Email == email {
			copy := *p
			return &copy, nil
		}
	}
	return nil, nil
}

func (m *mockProfileRepo) Update(_ context.Context, profile *model.Profile) error {
	copy := *profile
	m.profiles[profile.ID] = &copy
	return nil
}

func (m *mockProfileRepo) PaginateLoginLogs(_ context.Context, _ int, _ int, _ repository.LoginLogFilters) ([]model.ProfileLoginLog, int64, error) {
	return []model.ProfileLoginLog{}, 0, nil
}

type mockHasher struct{}

func (mockHasher) HashPassword(password string) (string, error) {
	if password == "" {
		return "", errors.New("empty password")
	}
	return "hashed:" + password, nil
}

func TestProfileService_UpdateEmailConflict(t *testing.T) {
	repo := newMockProfileRepo()
	repo.profiles[1] = &model.Profile{ID: 1, Email: "a@test.com", RealName: "a"}
	repo.profiles[2] = &model.Profile{ID: 2, Email: "b@test.com", RealName: "b"}

	svc := NewProfileService(repo, mockHasher{}, logger.GetLogger("profile_test"))
	newEmail := "b@test.com"
	_, err := svc.Update(context.Background(), 1, UpdateProfileInput{Email: &newEmail})
	if !errors.Is(err, domainerrors.ErrEmailExists) {
		t.Fatalf("err = %v, want ErrEmailExists", err)
	}
}

func TestProfileService_ResetPassword(t *testing.T) {
	repo := newMockProfileRepo()
	repo.profiles[1] = &model.Profile{ID: 1, Email: "a@test.com", Password: "old"}

	svc := NewProfileService(repo, mockHasher{}, logger.GetLogger("profile_test"))
	if err := svc.ResetPassword(context.Background(), 1, "new-password"); err != nil {
		t.Fatalf("ResetPassword() err = %v", err)
	}
	updated := repo.profiles[1]
	if updated.Password != "hashed:new-password" {
		t.Fatalf("Password = %s, want hashed:new-password", updated.Password)
	}
}
