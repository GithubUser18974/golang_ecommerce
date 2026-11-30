package products_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/sikozonpc/ecom/internal/products"
)

type mockService struct {
	products []products.Product
}

func (m *mockService) ListProducts(ctx context.Context, limit, offset int) ([]products.Product, error) {
	return m.products, nil
}

func (m *mockService) GetProductByID(ctx context.Context, id int64) (*products.Product, error) {
	for _, p := range m.products {
		if p.ID == id {
			return &p, nil
		}
	}
	return nil, products.ErrProductNotFound
}

func (m *mockService) CreateProduct(ctx context.Context, input products.CreateProductDTO) (*products.Product, error) {
	p := products.Product{
		ID:          int64(len(m.products) + 1),
		Name:        input.Name,
		Slug:        input.Slug,
		Description: input.Description,
		Price:       input.Price,
		Stock:       input.Stock,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	m.products = append(m.products, p)
	return &p, nil
}

func TestProductsHandler(t *testing.T) {
	svc := &mockService{
		products: []products.Product{
			{ID: 1, Name: "Sneakers", Slug: "sneakers", Price: 99.99, Stock: 10},
		},
	}
	h := products.NewHandler(svc)

	r := chi.NewRouter()
	r.Get("/products", h.ListProducts)
	r.Get("/products/{id}", h.GetProduct)
	r.Post("/products", h.CreateProduct)

	t.Run("List products", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/products", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected status 200, got %d", rec.Code)
		}
	})

	t.Run("Get product by ID", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/products/1", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected status 200, got %d", rec.Code)
		}
	})

	t.Run("Create product validation", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/products", bytes.NewBufferString(`{"name":"","price":-10}`))
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected status 400, got %d", rec.Code)
		}
	})
}
