package user

import (
	"errors"

	"gorm.io/gorm"

	"carcarepro/apps/api/internal/pagination"
)

type Repository interface {
	List(filters ListFilters, page pagination.Query) ([]User, int64, error)
	FindByID(companyID string, userID string) (User, error)
	Create(user User, branchIDs []string) (User, error)
	Update(user User, branchIDs []string, replaceBranches bool) (User, error)
	Delete(user User) error
}

type GormRepository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) GormRepository {
	return GormRepository{db: db}
}

func (r GormRepository) List(filters ListFilters, page pagination.Query) ([]User, int64, error) {
	query := r.db.Model(&User{}).Where("users.company_id = ?", filters.CompanyID)

	if len(filters.BranchIDs) > 0 {
		query = query.Joins("JOIN user_branch_permissions ubp ON ubp.user_id = users.id").
			Where("ubp.branch_id IN ?", filters.BranchIDs).
			Distinct("users.id")
	}

	if filters.Query != "" {
		like := "%" + filters.Query + "%"
		query = query.Where("users.name LIKE ? OR users.email LIKE ? OR users.phone LIKE ?", like, like, like)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var users []User
	if err := query.Preload("BranchPermissions").
		Order("users.created_at DESC").
		Offset(page.Offset()).
		Limit(page.Limit()).
		Find(&users).Error; err != nil {
		return nil, 0, err
	}

	return users, total, nil
}

func (r GormRepository) FindByID(companyID string, userID string) (User, error) {
	var user User
	err := r.db.Preload("BranchPermissions").
		Where("company_id = ? AND id = ?", companyID, userID).
		First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return User{}, ErrNotFound
	}
	return user, err
}

func (r GormRepository) Create(user User, branchIDs []string) (User, error) {
	if err := r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&user).Error; err != nil {
			return err
		}
		return replaceBranchPermissions(tx, user.ID, branchIDs)
	}); err != nil {
		return User{}, err
	}

	return r.FindByID(user.CompanyID, user.ID)
}

func (r GormRepository) Update(user User, branchIDs []string, replaceBranches bool) (User, error) {
	if err := r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(&user).Error; err != nil {
			return err
		}
		if replaceBranches {
			return replaceBranchPermissions(tx, user.ID, branchIDs)
		}
		return nil
	}); err != nil {
		return User{}, err
	}

	return r.FindByID(user.CompanyID, user.ID)
}

func (r GormRepository) Delete(user User) error {
	return r.db.Delete(&user).Error
}

func replaceBranchPermissions(tx *gorm.DB, userID string, branchIDs []string) error {
	if err := tx.Where("user_id = ?", userID).Delete(&UserBranchPermission{}).Error; err != nil {
		return err
	}

	permissions := make([]UserBranchPermission, 0, len(branchIDs))
	for _, branchID := range branchIDs {
		permissions = append(permissions, UserBranchPermission{
			UserID:   userID,
			BranchID: branchID,
		})
	}
	if len(permissions) == 0 {
		return nil
	}

	return tx.Create(&permissions).Error
}
