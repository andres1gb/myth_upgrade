package models

import (
	"gorm.io/gorm"
)

// to add new filters, include it in the struct
// and add filter logic to Find(filter ProductFilter) method
type ProductFilter struct {
	Categories []string
	MaxPrice   float64
}

type ProductRepository interface {
	FindAll() ([]Product, error) // not required, but allows for more semantic code
	Find(filter ProductFilter) ([]Product, error)
}

type gormProductRepository struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) ProductRepository {
	return &gormProductRepository{
		db: db,
	}
}

func (r *gormProductRepository) FindAll() ([]Product, error) {
	return r.Find(ProductFilter{})
}

func (r *gormProductRepository) Find(filter ProductFilter) ([]Product, error) {
	var products []Product
	query := r.db.Preload("Variants").Preload("Category")

	// Apply category filter if provided using JOIN
	if len(filter.Categories) > 0 {
		query = query.Joins("JOIN categories ON categories.id = products.category_id").
			Where("categories.code IN ?", filter.Categories)
	}

	// Apply max price filter if provided
	if filter.MaxPrice > 0 {
		query = query.Where("price <= ?", filter.MaxPrice)
	}

	// Debug: Print the SQL query
	// fmt.Printf("Executing query: %s\n", query.Statement.SQL.String())
	// fmt.Printf("Query vars: %v\n", query.Statement.Vars)

	if err := query.Find(&products).Error; err != nil {
		return nil, err
	}
	return products, nil
}
