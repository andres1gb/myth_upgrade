package catalog

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mytheresa/go-hiring-challenge/models"
)

// MockCategoryRepository is a mock implementation of the CategoryRepository interface.
type MockCategoryRepository struct {
	FindAllFunc func() ([]models.Category, error)
	CreateFunc  func(category *models.Category) error
}

func (m *MockCategoryRepository) FindAll() ([]models.Category, error) {
	return m.FindAllFunc()
}

func (m *MockCategoryRepository) Create(category *models.Category) error {
	return m.CreateFunc(category)
}

func TestListCategories(t *testing.T) {
	mockRepo := &MockCategoryRepository{
		FindAllFunc: func() ([]models.Category, error) {
			return []models.Category{
				{ID: 1, Code: "cat1", Name: "Category 1"},
				{ID: 2, Code: "cat2", Name: "Category 2"},
			}, nil
		},
	}

	handler := NewCategoryHandler(mockRepo)

	req, err := http.NewRequest("GET", "/categories", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler.ListCategories(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	body := rr.Body.String()
	expected := `[{"ID":1,"Code":"cat1","Name":"Category 1"},{"ID":2,"Code":"cat2","Name":"Category 2"}]` + "\n"
	if body != expected {
		t.Errorf("handler returned unexpected body: got %v want %v", rr.Body.String(), expected)
	}
}

func TestCreateCategory(t *testing.T) {
	mockRepo := &MockCategoryRepository{
		CreateFunc: func(category *models.Category) error {
			return nil
		},
	}

	handler := NewCategoryHandler(mockRepo)

	category := models.Category{Code: "cat3", Name: "Category 3"}
	body, _ := json.Marshal(category)
	req, err := http.NewRequest("POST", "/categories", bytes.NewBuffer(body))
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler.CreateCategory(rr, req)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
	}

	expected := `{"ID":0,"Code":"cat3","Name":"Category 3"}` + "\n"
	if rr.Body.String() != expected {
		t.Errorf("handler returned unexpected body: got %v want %v", rr.Body.String(), expected)
	}
}
