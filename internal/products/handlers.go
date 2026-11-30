package products

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/sikozonpc/ecom/internal/json"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{
		service: service,
	}
}

// ListProducts handles GET /products
func (h *Handler) ListProducts(w http.ResponseWriter, r *http.Request) {
	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")

	limit := 20
	offset := 0

	if limitStr != "" {
		if val, err := strconv.Atoi(limitStr); err == nil && val > 0 {
			limit = val
		}
	}
	if offsetStr != "" {
		if val, err := strconv.Atoi(offsetStr); err == nil && val >= 0 {
			offset = val
		}
	}

	productsList, err := h.service.ListProducts(r.Context(), limit, offset)
	if err != nil {
		json.WriteError(w, http.StatusInternalServerError, "Failed to list products")
		return
	}

	_ = json.Write(w, http.StatusOK, map[string]any{
		"products": productsList,
		"limit":    limit,
		"offset":   offset,
		"count":    len(productsList),
	})
}

// GetProduct handles GET /products/{id}
func (h *Handler) GetProduct(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		json.WriteError(w, http.StatusBadRequest, "Invalid product ID")
		return
	}

	product, err := h.service.GetProductByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, ErrProductNotFound) {
			json.WriteError(w, http.StatusNotFound, "Product not found")
			return
		}
		json.WriteError(w, http.StatusInternalServerError, "Failed to retrieve product")
		return
	}

	_ = json.Write(w, http.StatusOK, product)
}

// CreateProduct handles POST /products
func (h *Handler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	var input CreateProductDTO
	if err := json.Read(w, r, &input); err != nil {
		json.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	input.Name = strings.TrimSpace(input.Name)
	if input.Name == "" {
		json.WriteError(w, http.StatusBadRequest, "Product name is required")
		return
	}
	if input.Price < 0 {
		json.WriteError(w, http.StatusBadRequest, "Price must be non-negative")
		return
	}
	if input.Stock < 0 {
		json.WriteError(w, http.StatusBadRequest, "Stock must be non-negative")
		return
	}

	product, err := h.service.CreateProduct(r.Context(), input)
	if err != nil {
		if errors.Is(err, ErrDuplicateSlug) {
			json.WriteError(w, http.StatusConflict, "A product with this slug already exists")
			return
		}
		json.WriteError(w, http.StatusInternalServerError, "Failed to create product")
		return
	}

	_ = json.Write(w, http.StatusCreated, product)
}
