package user

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID                string                 `gorm:"primaryKey;type:char(36)"`
	CompanyID         string                 `gorm:"type:char(36);not null;index"`
	Name              string                 `gorm:"size:255;not null"`
	Email             string                 `gorm:"size:255;not null"`
	Phone             *string                `gorm:"size:50"`
	Role              string                 `gorm:"size:50;not null;index"`
	PasswordHash      *string                `gorm:"size:255"`
	IsActive          bool                   `gorm:"not null;default:true"`
	BranchPermissions []UserBranchPermission `gorm:"foreignKey:UserID"`
	CreatedAt         time.Time              `gorm:"autoCreateTime"`
	UpdatedAt         time.Time              `gorm:"autoUpdateTime"`
	DeletedAt         gorm.DeletedAt         `gorm:"index"`
}

func (User) TableName() string {
	return "users"
}

type UserBranchPermission struct {
	UserID    string    `gorm:"primaryKey;type:char(36)"`
	BranchID  string    `gorm:"primaryKey;type:char(36)"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
}

func (UserBranchPermission) TableName() string {
	return "user_branch_permissions"
}
