package company

import (
	"errors"

	"gorm.io/gorm"
)

type Repository interface {
	FindByID(id string) (Company, error)
	Update(company Company) (Company, error)
}

type GormRepository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) GormRepository {
	return GormRepository{db: db}
}

func (r GormRepository) FindByID(id string) (Company, error) {
	var company Company
	err := r.db.Where("id = ?", id).First(&company).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Company{}, ErrNotFound
	}
	return company, err
}

func (r GormRepository) Update(company Company) (Company, error) {
	if err := r.db.Save(&company).Error; err != nil {
		return Company{}, err
	}
	return company, nil
}
