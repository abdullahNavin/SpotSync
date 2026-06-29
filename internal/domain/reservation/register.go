package reservation

import (
	"spotsync/internal/auth"
	"spotsync/internal/config"
	"spotsync/internal/middlewares"

	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

func RegisterRoutes(api *echo.Group, db *gorm.DB, cfg *config.Config) {
	jwtService := auth.NewJWTService(cfg.JWTSecret)
	repo := NewRepository(db)
	svc := NewService(repo)
	handler := NewHandler(svc)

	reservations := api.Group("/reservations", middlewares.AuthMiddleware(jwtService))
	reservations.POST("", handler.Create)
	reservations.GET("/my-reservations", handler.ListMine)
	reservations.DELETE("/:id", handler.Cancel)
	reservations.GET("", handler.ListAll, middlewares.RequireRole("admin"))
}
