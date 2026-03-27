package repository

import (
	"context"

	"github.com/KOMKZ/go-yogan-domain-profile/model"
	"gorm.io/gorm"
)

type ProfileMySQLRepository struct {
	db *gorm.DB
}

func NewProfileMySQLRepository(db *gorm.DB) *ProfileMySQLRepository {
	return &ProfileMySQLRepository{db: db}
}

func (r *ProfileMySQLRepository) FindByID(ctx context.Context, id uint) (*model.Profile, error) {
	var profile model.Profile
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&profile).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &profile, nil
}

func (r *ProfileMySQLRepository) FindByEmail(ctx context.Context, email string) (*model.Profile, error) {
	var profile model.Profile
	err := r.db.WithContext(ctx).Where("email = ?", email).First(&profile).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &profile, nil
}

func (r *ProfileMySQLRepository) Update(ctx context.Context, profile *model.Profile) error {
	return r.db.WithContext(ctx).Save(profile).Error
}

func (r *ProfileMySQLRepository) PaginateLoginLogs(ctx context.Context, page, pageSize int, filters LoginLogFilters) ([]model.ProfileLoginLog, int64, error) {
	list := make([]model.ProfileLoginLog, 0)
	var total int64

	query := r.db.WithContext(ctx).Model(&model.ProfileLoginLog{})
	if filters.UserID != nil {
		query = query.Where("user_id = ?", *filters.UserID)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Order("id DESC").Offset(offset).Limit(pageSize).Find(&list).Error; err != nil {
		return nil, 0, err
	}

	return list, total, nil
}
