package middleware

import (
	"fmt"
	"log"
	"net/http"

	"github.com/labstack/echo/v4"
)

func Recovery() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			defer func() {
				if r := recover(); r != nil {
					log.Printf("[PANIC] %s %s: %v", c.Request().Method, c.Request().URL.Path, r)
					c.JSON(http.StatusInternalServerError, map[string]string{
						"code":    "INTERNAL_ERROR",
						"message": fmt.Sprintf("internal server error: %v", r),
					})
				}
			}()
			return next(c)
		}
	}
}
