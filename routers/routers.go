package routers

import (
	"github.com/labstack/echo/v4"
	"github.com/yuno/zafari-checkout/common/constants"
	"github.com/yuno/zafari-checkout/controllers"
)

type Controllers struct {
	Health   *controllers.HealthController
	Convert  *controllers.ConvertController
	Products *controllers.ProductsController
	Rates    *controllers.RatesController
	Checkout *controllers.CheckoutController
}

func Register(e *echo.Echo, ctrl *Controllers) {
	base := e.Group(constants.BasePath)

	base.GET(constants.HealthCheck, ctrl.Health.HealthCheck)

	v1 := base.Group(constants.V1)

	v1.POST(constants.Convert, ctrl.Convert.Convert)
	v1.GET(constants.Rates, ctrl.Rates.GetRates)
	v1.GET(constants.Products, ctrl.Products.ListProducts)
	v1.GET(constants.ProductByID, ctrl.Products.GetProduct)
	v1.POST(constants.Checkout, ctrl.Checkout.CreateSession)
	v1.GET(constants.CheckoutByID, ctrl.Checkout.GetSession)
	v1.POST(constants.CheckoutPay, ctrl.Checkout.Pay)
}
