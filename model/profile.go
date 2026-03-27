package model

import "time"

type Profile struct {
	ID              uint       `gorm:"primarykey" json:"id"`
	Username        string     `gorm:"size:50;uniqueIndex;not null" json:"username"`
	Password        string     `gorm:"size:255;not null" json:"-"`
	RealName        string     `gorm:"size:50" json:"real_name"`
	Email           string     `gorm:"size:100;uniqueIndex" json:"email"`
	Phone           string     `gorm:"size:20" json:"phone"`
	Avatar          string     `gorm:"size:500" json:"avatar"`
	AvatarStorageID string     `gorm:"size:255;column:avatar_storage_id" json:"avatar_storage_id"`
	Role            int8       `gorm:"default:2" json:"role"`
	Status          int8       `gorm:"default:1" json:"status"`
	LastLoginAt     *time.Time `json:"last_login_at"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

func (Profile) TableName() string {
	return "admins"
}

func (p *Profile) GetAvatarURL(storageBaseURL string) string {
	if p.Avatar != "" {
		return p.Avatar
	}
	if p.AvatarStorageID != "" {
		return storageBaseURL + "/" + p.AvatarStorageID
	}
	return ""
}
