package branch

import (
	"time"

	"gorm.io/gorm"
)

type Branch struct {
	ID        string         `gorm:"primaryKey;type:char(36)"`
	CompanyID string         `gorm:"type:char(36);not null;index"`
	Name      string         `gorm:"size:255;not null"`
	Code      *string        `gorm:"size:50"`
	Phone     *string        `gorm:"size:50"`
	Address   *string        `gorm:"type:text"`
	CreatedAt time.Time      `gorm:"autoCreateTime"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime"`
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

func (Branch) TableName() string {
	return "branches"
}
