package user

import (
	"errors"
	"net/http"

	"spotsync/internal/domain/user/dto"
	"spotsync/internal/httpresponse"

	"github.com/labstack/echo/v4"
)

type handler struct {
	service *service
}

func NewHandler(service *service) *handler {
	return &handler{service: service}
}

func (h *handler) Register(c echo.Context) error {
	var req dto.RegisterRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, httpresponse.Error("Invalid request payload", err.Error()))
	}
	if err := c.Validate(&req); err != nil {
		return c.JSON(http.StatusBadRequest, httpresponse.Error("Validation failed", err.Error()))
	}

	response, err := h.service.Register(req)
	if err != nil {
		if errors.Is(err, ErrUserAlreadyExists) {
			return c.JSON(http.StatusConflict, httpresponse.Error("User already exists", err.Error()))
		}
		return c.JSON(http.StatusInternalServerError, httpresponse.Error("Failed to register user", "unexpected server error"))
	}

	return c.JSON(http.StatusCreated, httpresponse.Success("User registered successfully", response))
}

func (h *handler) Login(c echo.Context) error {
	var req dto.LoginRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, httpresponse.Error("Invalid request payload", err.Error()))
	}
	if err := c.Validate(&req); err != nil {
		return c.JSON(http.StatusBadRequest, httpresponse.Error("Validation failed", err.Error()))
	}

	response, err := h.service.Login(req)
	if err != nil {
		if errors.Is(err, ErrInvalidCredentials) {
			return c.JSON(http.StatusUnauthorized, httpresponse.Error("Cannot login user", err.Error()))
		}
		return c.JSON(http.StatusInternalServerError, httpresponse.Error("Failed to login user", "unexpected server error"))
	}

	return c.JSON(http.StatusOK, httpresponse.Success("Login successful", response))
}
