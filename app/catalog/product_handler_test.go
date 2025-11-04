package catalog

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mytheresa/go-hiring-challenge/models"
	"github.com/shopspring/decimal"
)

// MockProductRepository is a mock implementation of the ProductRepository interface.
type MockProductRepository struct {
	FindFunc       func(filter models.ProductFilter) ([]models.Product, int, error)
	FindAllFunc    func() ([]models.Product, error)
	FindByCodeFunc func(code string) (*models.Product, error)
	CountFunc      func(filter models.ProductFilter) (int, error)
}

func (m *MockProductRepository) FindAll() ([]models.Product, error) {
	return m.FindAllFunc()
}

func (m *MockProductRepository) FindByCode(code string) (*models.Product, error) {
	return m.FindByCodeFunc(code)
}

func (m *MockProductRepository) Count(filter models.ProductFilter) (int, error) {
	return 0, nil
}

func (m *MockProductRepository) Find(filter models.ProductFilter) ([]models.Product, int, error) {
	return nil, 0, nil
}

// ProductHandler handles HTTP requests for products.
type ProductHandler struct {
	productRepo models.ProductRepository
}

// NewProductHandler creates a new instance of ProductHandler.
func NewProductHandler(productRepo models.ProductRepository) *ProductHandler {
	return &ProductHandler{
		productRepo: productRepo,
	}
}

// ListProducts handles GET requests to list all products.
func (h *ProductHandler) ListProducts(w http.ResponseWriter, r *http.Request) {
	products, err := h.productRepo.FindAll()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(products)
}

// GetProductByCode handles GET requests to get a product by its code.
func (h *ProductHandler) GetProductByCode(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	product, err := h.productRepo.FindByCode(code)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(product)
}

func TestListProducts(t *testing.T) {
	mockRepo := &MockProductRepository{
		FindAllFunc: func() ([]models.Product, error) {
			return []models.Product{
				{
					ID:         1,
					Code:       "prod1",
					Price:      decimal.NewFromInt(100),
					CategoryID: 1,
					Category: models.Category{
						ID:   1,
						Code: "electronics",
						Name: "Electronics",
					},
				},
				{
					ID:         2,
					Code:       "prod2",
					Price:      decimal.NewFromInt(200),
					CategoryID: 2,
					Category: models.Category{
						ID:   2,
						Code: "clothing",
						Name: "Clothing",
					},
				},
			}, nil
		},
	}

	handler := NewProductHandler(mockRepo)

	req, err := http.NewRequest("GET", "/catalog", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler.ListProducts(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	expected := `[{"ID":1,"Code":"prod1","Price":"100","CategoryID":1,"Category":{"ID":1,"Code":"electronics","Name":"Electronics"},"Variants":null},{"ID":2,"Code":"prod2","Price":"200","CategoryID":2,"Category":{"ID":2,"Code":"clothing","Name":"Clothing"},"Variants":null}]` + "\n"
	if rr.Body.String() != expected {
		t.Errorf("handler returned unexpected body: got %v want %v", rr.Body.String(), expected)
	}
}

func TestGetProductByCode(t *testing.T) {
	mockRepo := &MockProductRepository{
		FindByCodeFunc: func(code string) (*models.Product, error) {
			return &models.Product{
				ID:         1,
				Code:       "prod1",
				Price:      decimal.NewFromInt(100),
				CategoryID: 1,
				Category: models.Category{
					ID:   1,
					Code: "electronics",
					Name: "Electronics",
				},
			}, nil
		},
	}

	handler := NewProductHandler(mockRepo)

	req, err := http.NewRequest("GET", "/catalog/prod1", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler.GetProductByCode(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	expected := `{"ID":1,"Code":"prod1","Price":"100","CategoryID":1,"Category":{"ID":1,"Code":"electronics","Name":"Electronics"},"Variants":null}` + "\n"
	if rr.Body.String() != expected {
		t.Errorf("handler returned unexpected body: got %v want %v", rr.Body.String(), expected)
	}
}
