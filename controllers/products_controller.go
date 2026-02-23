package controllers

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/yuno/zafari-checkout/response"
	"github.com/yuno/zafari-checkout/services"
)

type ProductsController struct {
	productSvc *services.ProductService
}

func NewProductsController(productSvc *services.ProductService) *ProductsController {
	return &ProductsController{productSvc: productSvc}
}

func (ctrl *ProductsController) ListProducts(c echo.Context) error {
	products := ctrl.productSvc.List()
	resp := make([]response.ProductResponse, len(products))
	for i, p := range products {
		resp[i] = response.ProductResponse{
			ID:       p.ID,
			Name:     p.Name,
			Price:    p.Price,
			Currency: p.Currency,
			Merchant: p.Merchant,
			Image:    p.Image,
		}
	}
	return c.JSON(http.StatusOK, response.ProductListResponse{Products: resp})
}

func (ctrl *ProductsController) GetProduct(c echo.Context) error {
	id := c.Param("id")
	p, err := ctrl.productSvc.GetByID(id)
	if err != nil {
		return response.NewErrorResponse(c, http.StatusNotFound, "PRODUCT_NOT_FOUND", err.Error())
	}

	return c.JSON(http.StatusOK, response.ProductResponse{
		ID:       p.ID,
		Name:     p.Name,
		Price:    p.Price,
		Currency: p.Currency,
		Merchant: p.Merchant,
		Image:    p.Image,
	})
}
