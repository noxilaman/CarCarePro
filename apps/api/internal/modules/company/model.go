package company

import (
	"time"

	"gorm.io/gorm"
)

type Company struct {
	ID        string         `gorm:"primaryKey;type:char(36)"`
	Name      string         `gorm:"size:255;not null"`
	LegalName *string        `gorm:"size:255"`
	Phone     *string        `gorm:"size:50"`
	Email     *string        `gorm:"size:255"`
	CreatedAt time.Time      `gorm:"autoCreateTime"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime"`
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

func (Company) TableName() string {
	return "companies"
}
