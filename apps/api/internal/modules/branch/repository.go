package branch

import (
	"errors"

	"gorm.io/gorm"

	"carcarepro/apps/api/internal/pagination"
)

type Repository interface {
	List(filters ListFilters, page pagination.Query) ([]Branch, int64, error)
	FindByID(companyID string, branchID string) (Branch, error)
	Create(branch Branch) (Branch, error)
	Update(branch Branch) (Branch, error)
	Delete(branch Branch) error
}

type GormRepository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) GormRepository {
	return GormRepository{db: db}
}

func (r GormRepository) List(filters ListFilters, page pagination.Query) ([]Branch, int64, error) {
	query := r.db.Model(&Branch{}).Where("company_id = ?", filters.CompanyID)

	if len(filters.BranchIDs) > 0 {
		query = query.Where("id IN ?", filters.BranchIDs)
	}

	if filters.Query != "" {
		like := "%" + filters.Query + "%"
		query = query.Where("name LIKE ? OR code LIKE ?", like, like)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var branches []Branch
	if err := query.Order("created_at DESC").Offset(page.Offset()).Limit(page.Limit()).Find(&branches).Error; err != nil {
		return nil, 0, err
	}

	return branches, total, nil
}

func (r GormRepository) FindByID(companyID string, branchID string) (Branch, error) {
	var branch Branch
	err := r.db.Where("company_id = ? AND id = ?", companyID, branchID).First(&branch).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Branch{}, ErrNotFound
	}
	return branch, err
}

func (r GormRepository) Create(branch Branch) (Branch, error) {
	if err := r.db.Create(&branch).Error; err != nil {
		return Branch{}, err
	}
	return branch, nil
}

func (r GormRepository) Update(branch Branch) (Branch, error) {
	if err := r.db.Save(&branch).Error; err != nil {
		return Branch{}, err
	}
	return branch, nil
}

func (r GormRepository) Delete(branch Branch) error {
	return r.db.Delete(&branch).Error
}
