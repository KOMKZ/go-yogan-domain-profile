package repository

import (
	"context"

	"github.com/KOMKZ/go-yogan-domain-profile/model"
)

type LoginLogFilters struct {
	UserID *uint
}

type ProfileRepository interface {
	FindByID(ctx context.Context, id uint) (*model.Profile, error)
	FindByEmail(ctx context.Context, email string) (*model.Profile, error)
	Update(ctx context.Context, profile *model.Profile) error
	PaginateLoginLogs(ctx context.Context, page, pageSize int, filters LoginLogFilters) ([]model.ProfileLoginLog, int64, error)
}
