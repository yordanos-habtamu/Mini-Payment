package payments

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/labstack/echo/v4"
)

type Handler struct {
	service *Service
	validator *validator.Validate
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		service:   service,
		validator: validator.New(),
	}
}

func (h *Handler) Create(c echo.Context) error {
	var req CreatePaymentRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request")
	}

	if err := h.validator.Struct(req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	payment, err := h.service.CreatePayment(c.Request().Context(), &req)
	if err != nil {
		// Handle unique violation specifically
		if isUniqueViolation(err) {
			return echo.NewHTTPError(http.StatusConflict, "duplicate reference")
		}
		slog.Error("create payment failed", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "internal error")
	}

	return c.JSON(http.StatusCreated, map[string]any{
		"id":     payment.ID,
		"status": payment.Status,
	})
}

func (h *Handler) Get(c echo.Context) error {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid id")
	}

	payment, err := h.service.GetPayment(c.Request().Context(), id)
	if err != nil {
		slog.Error("get payment failed", "id", id, "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError)
	}
	if payment == nil {
		return echo.NewHTTPError(http.StatusNotFound)
	}

	return c.JSON(http.StatusOK, payment)
}

// Helper to detect unique violation (PostgreSQL error code 23505)
func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}