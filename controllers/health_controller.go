package controllers

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/yuno/zafari-checkout/common/constants"
	"github.com/yuno/zafari-checkout/response"
)

type HealthController struct{}

func NewHealthController() *HealthController {
	return &HealthController{}
}

func (h *HealthController) HealthCheck(c echo.Context) error {
	return c.JSON(http.StatusOK, response.HealthResponse{
		Status:  "ok",
		Service: constants.ServiceName,
		Version: constants.Version,
	})
}
