package models

import (
	"gorm.io/gorm"
)

type CategoryRepository interface {
	FindAll() ([]Category, error)
	Create(category *Category) error
}

type gormCategoryRepository struct {
	db *gorm.DB
}

func NewCategoryRepository(db *gorm.DB) CategoryRepository {
	return &gormCategoryRepository{
		db: db,
	}
}

func (r *gormCategoryRepository) FindAll() ([]Category, error) {
	var categories []Category
	if err := r.db.Find(&categories).Error; err != nil {
		return nil, err
	}
	return categories, nil
}

func (r *gormCategoryRepository) Create(category *Category) error {
	return r.db.Create(category).Error
}
