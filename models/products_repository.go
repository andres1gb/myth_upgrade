package models

import (
	"gorm.io/gorm"
)

type ProductRepository interface {
	GetAll() ([]Product, error)
}

type gormProductRepository struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) ProductRepository {
	return &gormProductRepository{
		db: db,
	}
}

func (r *gormProductRepository) GetAll() ([]Product, error) {
	var products []Product
	if err := r.db.Preload("Variants").Preload("Category").Find(&products).Error; err != nil {
		return nil, err
	}
	return products, nil
}
