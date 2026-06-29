package zone

import (
	"errors"
	"net/http"
	"strconv"

	"spotsync/internal/domain/zone/dto"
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
	var req dto.ZoneRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, httpresponse.Error("Invalid request payload", err.Error()))
	}
	if err := c.Validate(&req); err != nil {
		return c.JSON(http.StatusBadRequest, httpresponse.Error("Validation failed", err.Error()))
	}
	response, err := h.service.Create(req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, httpresponse.Error("Failed to create parking zone", "unexpected server error"))
	}
	return c.JSON(http.StatusCreated, httpresponse.Success("Parking zone created successfully", response))
}

func (h *handler) List(c echo.Context) error {
	response, err := h.service.List()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, httpresponse.Error("Failed to retrieve parking zones", "unexpected server error"))
	}
	return c.JSON(http.StatusOK, httpresponse.Success("Parking zones retrieved successfully", response))
}

func (h *handler) GetByID(c echo.Context) error {
	id, err := parseID(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, httpresponse.Error("Invalid parking zone id", err.Error()))
	}
	response, err := h.service.GetByID(id)
	if err != nil {
		if errors.Is(err, ErrZoneNotFound) {
			return c.JSON(http.StatusNotFound, httpresponse.Error("Parking zone not found", err.Error()))
		}
		return c.JSON(http.StatusInternalServerError, httpresponse.Error("Failed to retrieve parking zone", "unexpected server error"))
	}
	return c.JSON(http.StatusOK, httpresponse.Success("Parking zone retrieved successfully", response))
}

func (h *handler) Update(c echo.Context) error {
	id, err := parseID(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, httpresponse.Error("Invalid parking zone id", err.Error()))
	}
	var req dto.ZoneRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, httpresponse.Error("Invalid request payload", err.Error()))
	}
	if err := c.Validate(&req); err != nil {
		return c.JSON(http.StatusBadRequest, httpresponse.Error("Validation failed", err.Error()))
	}
	response, err := h.service.Update(id, req)
	if err != nil {
		if errors.Is(err, ErrZoneNotFound) {
			return c.JSON(http.StatusNotFound, httpresponse.Error("Parking zone not found", err.Error()))
		}
		return c.JSON(http.StatusInternalServerError, httpresponse.Error("Failed to update parking zone", "unexpected server error"))
	}
	return c.JSON(http.StatusOK, httpresponse.Success("Parking zone updated successfully", response))
}

func (h *handler) Delete(c echo.Context) error {
	id, err := parseID(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, httpresponse.Error("Invalid parking zone id", err.Error()))
	}
	if err := h.service.Delete(id); err != nil {
		if errors.Is(err, ErrZoneNotFound) {
			return c.JSON(http.StatusNotFound, httpresponse.Error("Parking zone not found", err.Error()))
		}
		return c.JSON(http.StatusInternalServerError, httpresponse.Error("Failed to delete parking zone", "unexpected server error"))
	}
	return c.JSON(http.StatusOK, httpresponse.Success("Parking zone deleted successfully", nil))
}

func parseID(value string) (uint, error) {
	id, err := strconv.ParseUint(value, 10, 64)
	return uint(id), err
}
