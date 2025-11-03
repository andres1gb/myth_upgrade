package models

import (
	"gorm.io/gorm"
)

// to add new filters, include it in the struct
// and add filter logic to Find(filter ProductFilter) method
type ProductFilter struct {
	Categories []string
	MaxPrice   float64
	Offset     int // Starting position (default: 0)
	Limit      int // Page size (default: 10, max: 100)
}

type ProductRepository interface {
	FindAll() ([]Product, error)                       // not required, but allows for more semantic code
	Find(filter ProductFilter) ([]Product, int, error) // Returns products and total count
	Count(filter ProductFilter) (int, error)           // Returns total count for pagination
	FindByCode(code string) (*Product, error)          // Returns a product by its code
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
	// Create filter with no pagination to get all products
	filter := ProductFilter{
		Offset: 0,
		Limit:  0, // 0 means no limit
	}

	// Get all products
	products, _, err := r.Find(filter)
	return products, err
}

// applyFilters applies all filters to the query
func (r *gormProductRepository) applyFilters(query *gorm.DB, filter ProductFilter) *gorm.DB {
	// Apply category filter if provided using JOIN
	if len(filter.Categories) > 0 {
		query = query.Joins("JOIN categories ON categories.id = products.category_id").
			Where("categories.code IN ?", filter.Categories)
	}

	// Apply max price filter if provided
	if filter.MaxPrice > 0 {
		query = query.Where("price <= ?", filter.MaxPrice)
	}

	return query
}

func (r *gormProductRepository) Count(filter ProductFilter) (int, error) {
	query := r.db.Model(&Product{})

	// Apply filters using the new method
	query = r.applyFilters(query, filter)

	// Count matching products
	var count int64
	if err := query.Count(&count).Error; err != nil {
		return 0, err
	}

	return int(count), nil
}

func (r *gormProductRepository) Find(filter ProductFilter) ([]Product, int, error) {
	// Get total count
	total, err := r.Count(filter)
	if err != nil {
		return nil, 0, err
	}

	// Apply pagination to query
	query := r.db.Preload("Variants").Preload("Category")

	// Apply filters using the new method
	query = r.applyFilters(query, filter)

	// Apply pagination
	// Only apply limit if it's greater than 0 (0 means no limit)
	if filter.Limit > 0 {
		query = query.Limit(filter.Limit)
	}
	if filter.Offset > 0 {
		query = query.Offset(filter.Offset)
	}

	// Execute query
	var products []Product
	if err := query.Find(&products).Error; err != nil {
		return nil, 0, err
	}

	return products, total, nil
}

func (r *gormProductRepository) FindByCode(code string) (*Product, error) {
	var product Product
	if err := r.db.Preload("Variants").Preload("Category").Where("code = ?", code).First(&product).Error; err != nil {
		return nil, err
	}
	return &product, nil
}
