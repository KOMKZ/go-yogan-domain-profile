package service

import (
	"context"
	"strings"

	domainerrors "github.com/KOMKZ/go-yogan-domain-profile/errors"
	"github.com/KOMKZ/go-yogan-domain-profile/model"
	"github.com/KOMKZ/go-yogan-domain-profile/repository"
	"github.com/KOMKZ/go-yogan-framework/logger"
	"go.uber.org/zap"
)

type PasswordHasher interface {
	HashPassword(password string) (string, error)
}

type ProfileService struct {
	repo   repository.ProfileRepository
	hasher PasswordHasher
	logger *logger.CtxZapLogger
}

type UpdateProfileInput struct {
	RealName        *string
	Email           *string
	Avatar          *string
	AvatarStorageID *string
}

type PaginateLoginLogInput struct {
	UserID *uint
}

func NewProfileService(repo repository.ProfileRepository, hasher PasswordHasher, log *logger.CtxZapLogger) *ProfileService {
	return &ProfileService{repo: repo, hasher: hasher, logger: log}
}

func (s *ProfileService) GetByID(ctx context.Context, id uint) (*model.Profile, error) {
	profile, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if profile == nil {
		return nil, domainerrors.ErrProfileNotFound
	}
	return profile, nil
}

func (s *ProfileService) Update(ctx context.Context, id uint, input UpdateProfileInput) (*model.Profile, error) {
	profile, err := s.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if input.RealName != nil {
		profile.RealName = *input.RealName
	}
	if input.Email != nil {
		email := strings.TrimSpace(*input.Email)
		if email != "" && email != profile.Email {
			existing, err := s.repo.FindByEmail(ctx, email)
			if err != nil {
				return nil, err
			}
			if existing != nil && existing.ID != id {
				return nil, domainerrors.ErrEmailExists
			}
		}
		profile.Email = email
	}
	if input.Avatar != nil {
		profile.Avatar = strings.TrimSpace(*input.Avatar)
	}
	if input.AvatarStorageID != nil {
		profile.AvatarStorageID = strings.TrimSpace(*input.AvatarStorageID)
	}

	if err := s.repo.Update(ctx, profile); err != nil {
		s.logger.ErrorCtx(ctx, "update profile failed", zap.Uint("user_id", id), zap.Error(err))
		return nil, err
	}

	return profile, nil
}

func (s *ProfileService) ResetPassword(ctx context.Context, id uint, newPassword string) error {
	profile, err := s.GetByID(ctx, id)
	if err != nil {
		return err
	}

	hashed, err := s.hasher.HashPassword(newPassword)
	if err != nil {
		return err
	}

	profile.Password = hashed
	if err := s.repo.Update(ctx, profile); err != nil {
		s.logger.ErrorCtx(ctx, "reset profile password failed", zap.Uint("user_id", id), zap.Error(err))
		return err
	}

	return nil
}

func (s *ProfileService) PaginateLoginLogs(ctx context.Context, page, pageSize int, input PaginateLoginLogInput) ([]model.ProfileLoginLog, int64, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}

	return s.repo.PaginateLoginLogs(ctx, page, pageSize, repository.LoginLogFilters{UserID: input.UserID})
}
