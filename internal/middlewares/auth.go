package middlewares

import (
	"net/http"
	"strings"

	"spotsync/internal/auth"
	"spotsync/internal/httpresponse"

	"github.com/labstack/echo/v4"
)

func AuthMiddleware(jwtService auth.JWTService) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			authHeader := c.Request().Header.Get("Authorization")
			if authHeader == "" {
				return c.JSON(http.StatusUnauthorized, httpresponse.Error("Missing authorization header", "Authorization header is required"))
			}

			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) != 2 || parts[0] != "Bearer" || parts[1] == "" {
				return c.JSON(http.StatusUnauthorized, httpresponse.Error("Invalid authorization header", "Expected Bearer token"))
			}

			claims, err := jwtService.ValidateToken(parts[1])
			if err != nil {
				return c.JSON(http.StatusUnauthorized, httpresponse.Error("Invalid or expired token", err.Error()))
			}

			c.Set("user_id", claims.UserID)
			c.Set("role", claims.Role)
			return next(c)
		}
	}
}

func RequireRole(role string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			currentRole, _ := c.Get("role").(string)
			if currentRole != role {
				return c.JSON(http.StatusForbidden, httpresponse.Error("Insufficient permissions", "required role: "+role))
			}
			return next(c)
		}
	}
}
