package user

import (
	"spotsync/internal/auth"
	"spotsync/internal/config"

	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

func RegisterRoutes(api *echo.Group, db *gorm.DB, cfg *config.Config) {
	jwtService := auth.NewJWTService(cfg.JWTSecret)
	repo := NewRepository(db)
	svc := NewService(repo, jwtService)
	handler := NewHandler(svc)

	authGroup := api.Group("/auth")
	authGroup.POST("/register", handler.Register)
	authGroup.POST("/login", handler.Login)
}
