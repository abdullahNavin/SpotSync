package reservation

import (
	"errors"
	"net/http"
	"strconv"

	"spotsync/internal/domain/reservation/dto"
	"spotsync/internal/domain/zone"
	"spotsync/internal/httpresponse"

	"github.com/labstack/echo/v4"
)

type handler struct {
	service *service
}

func NewHandler(service *service) *handler {
	return &handler{service: service}
}

func (h *handler) Create(c echo.Context) error {
	userID, ok := c.Get("user_id").(uint)
	if !ok {
		return c.JSON(http.StatusUnauthorized, httpresponse.Error("Unauthorized", "missing user id"))
	}

	var req dto.CreateReservationRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, httpresponse.Error("Invalid request payload", err.Error()))
	}
	if err := c.Validate(&req); err != nil {
		return c.JSON(http.StatusBadRequest, httpresponse.Error("Validation failed", err.Error()))
	}

	response, err := h.service.Create(userID, req)
	if err != nil {
		switch {
		case errors.Is(err, zone.ErrZoneNotFound):
			return c.JSON(http.StatusNotFound, httpresponse.Error("Parking zone not found", err.Error()))
		case errors.Is(err, ErrZoneFull):
			return c.JSON(http.StatusConflict, httpresponse.Error("Parking zone is full", err.Error()))
		case errors.Is(err, ErrActiveLicensePlate):
			return c.JSON(http.StatusConflict, httpresponse.Error("License plate already has an active reservation", err.Error()))
		default:
			return c.JSON(http.StatusInternalServerError, httpresponse.Error("Failed to create reservation", "unexpected server error"))
		}
	}

	return c.JSON(http.StatusCreated, httpresponse.Success("Reservation confirmed successfully", response))
}

func (h *handler) ListMine(c echo.Context) error {
	userID, ok := c.Get("user_id").(uint)
	if !ok {
		return c.JSON(http.StatusUnauthorized, httpresponse.Error("Unauthorized", "missing user id"))
	}
	response, err := h.service.ListMine(userID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, httpresponse.Error("Failed to retrieve my reservations", "unexpected server error"))
	}
	return c.JSON(http.StatusOK, httpresponse.Success("My reservations retrieved successfully", response))
}

func (h *handler) ListAll(c echo.Context) error {
	response, err := h.service.ListAll()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, httpresponse.Error("Failed to retrieve reservations", "unexpected server error"))
	}
	return c.JSON(http.StatusOK, httpresponse.Success("Reservations retrieved successfully", response))
}

func (h *handler) Cancel(c echo.Context) error {
	id, err := parseID(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, httpresponse.Error("Invalid reservation id", err.Error()))
	}
	userID, ok := c.Get("user_id").(uint)
	if !ok {
		return c.JSON(http.StatusUnauthorized, httpresponse.Error("Unauthorized", "missing user id"))
	}
	role, _ := c.Get("role").(string)

	err = h.service.Cancel(id, userID, role)
	if err != nil {
		switch {
		case errors.Is(err, ErrReservationNotFound):
			return c.JSON(http.StatusNotFound, httpresponse.Error("Reservation not found", err.Error()))
		case errors.Is(err, ErrForbiddenCancellation):
			return c.JSON(http.StatusForbidden, httpresponse.Error("Cannot cancel reservation", err.Error()))
		default:
			return c.JSON(http.StatusInternalServerError, httpresponse.Error("Failed to cancel reservation", "unexpected server error"))
		}
	}

	return c.JSON(http.StatusOK, httpresponse.Success("Reservation cancelled successfully", nil))
}

func parseID(value string) (uint, error) {
	id, err := strconv.ParseUint(value, 10, 64)
	return uint(id), err
}
