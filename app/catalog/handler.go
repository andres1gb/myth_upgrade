package catalog

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/mytheresa/go-hiring-challenge/models"
)

type Response struct {
	Products []Product `json:"products"`
	Total    int       `json:"total"`
	Offset   int       `json:"offset"`
	Limit    int       `json:"limit"`
}

type Variant struct {
	ID    uint    `json:"id"`
	Name  string  `json:"name"`
	SKU   string  `json:"sku"`
	Price float64 `json:"price"`
}

type Product struct {
	Code     string    `json:"code"`
	Price    float64   `json:"price"`
	Category string    `json:"category,omitempty"`
	Variants []Variant `json:"variants,omitempty"`
}

type CatalogHandler struct {
	repo models.ProductRepository
}

func NewCatalogHandler(r models.ProductRepository) *CatalogHandler {
	return &CatalogHandler{
		repo: r,
	}
}

func (h *CatalogHandler) HandleGet(w http.ResponseWriter, r *http.Request) {
	category := r.URL.Query().Get("category")
	maxPriceStr := r.URL.Query().Get("maxPrice")
	offsetStr := r.URL.Query().Get("offset")
	limitStr := r.URL.Query().Get("limit")

	// Initialize filters object
	filter := models.ProductFilter{
		MaxPrice:   0,
		Offset:     0,
		Limit:      10,
		Categories: nil,
	}

	if offsetStr != "" {
		offset, err := strconv.Atoi(offsetStr)
		if err != nil || offset < 0 {
			http.Error(w, "Invalid offset parameter", http.StatusBadRequest)
			return
		}
		filter.Offset = offset
	}

	if limitStr != "" {
		limit, err := strconv.Atoi(limitStr)
		if err != nil || limit < 1 || limit > 100 {
			http.Error(w, "Invalid limit parameter (must be between 1-100)", http.StatusBadRequest)
			return
		}
		filter.Limit = limit
	}

	if maxPriceStr != "" {
		var err error
		maxPrice, err := strconv.ParseFloat(maxPriceStr, 64)
		if err != nil || maxPrice <= 0 {
			http.Error(w, "Invalid maxPrice parameter", http.StatusBadRequest)
			return
		}
		filter.MaxPrice = maxPrice
	}

	if category != "" {
		filter.Categories = []string{category}
	}

	// Get products and total count
	products, total, err := h.repo.Find(filter)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Map response
	responseProducts := make([]Product, len(products))
	for i, p := range products {
		responseProducts[i] = Product{
			Code:     p.Code,
			Price:    p.Price.InexactFloat64(),
			Category: p.Category.Code,
		}
	}

	// Return the products as a JSON response
	w.Header().Set("Content-Type", "application/json")

	response := Response{
		Products: responseProducts,
		Total:    total,
		Offset:   filter.Offset,
		Limit:    filter.Limit,
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}
func (h *CatalogHandler) HandleGetProductByCode(w http.ResponseWriter, r *http.Request) {

	code := strings.TrimPrefix(r.URL.Path, "/catalog/")
	if code == "" {
		http.Error(w, "Missing product code", http.StatusBadRequest)
		return
	}

	product, err := h.repo.FindByCode(code)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	responseProduct := Product{
		Code:     product.Code,
		Price:    product.Price.InexactFloat64(),
		Category: product.Category.Code,
		Variants: make([]Variant, len(product.Variants)),
	}

	for i, v := range product.Variants {
		variantPrice := v.Price.InexactFloat64()
		if variantPrice == 0 {
			variantPrice = product.Price.InexactFloat64()
		}
		responseProduct.Variants[i] = Variant{
			ID:    v.ID,
			Name:  v.Name,
			SKU:   v.SKU,
			Price: variantPrice,
		}
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(responseProduct); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}
