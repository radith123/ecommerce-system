package handler

import (
    "encoding/json"
    "net/http"
    "log"

    "github.com/google/uuid"
    "github.com/username/ecommerce-system/order-service/internal/domain"
    "github.com/username/ecommerce-system/order-service/internal/service"
	"github.com/username/ecommerce-system/order-service/internal/middleware"
	"github.com/go-playground/validator/v10"
)

var validate = validator.New()

type Handler struct {
    service *service.OrderService
}

func NewHandler(s *service.OrderService) *Handler {
    return &Handler{service: s}
}

type CreateOrderRequest struct {
    UserID string `json:"user_id" validate:"required"`
    Amount int  `json:"amount" validate:"required,gt=0"`
    ProductID string `json:"product_id" validate:"required"`
}

func (h *Handler) CreateOrder(w http.ResponseWriter, r *http.Request) {
    var req CreateOrderRequest

    err := json.NewDecoder(r.Body).Decode(&req)
    if err != nil {
        http.Error(w, "invalid request", 400)
        return
    }

	if err := validate.Struct(req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

    order := &domain.Order{
        ID:     uuid.New().String(),
        UserID: req.UserID,
        Amount: req.Amount,
        ProductID: req.ProductID,
    }

    err = h.service.Create(r.Context(), order)
    if err != nil {
        http.Error(w, err.Error(), 500)
        return
    }
	traceID := r.Context().Value(middleware.TraceIDKey)
	log.Println("trace_id:", traceID)

    w.WriteHeader(http.StatusCreated)
}