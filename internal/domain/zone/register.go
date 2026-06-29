package zone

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

	zones := api.Group("/zones")
	zones.GET("", handler.List)
	zones.GET("/:id", handler.GetByID)

	admin := zones.Group("", middlewares.AuthMiddleware(jwtService), middlewares.RequireRole("admin"))
	admin.POST("", handler.Create)
	admin.PUT("/:id", handler.Update)
	admin.DELETE("/:id", handler.Delete)
}
