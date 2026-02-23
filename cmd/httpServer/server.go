package httpServer

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/yuno/zafari-checkout/cache"
	"github.com/yuno/zafari-checkout/clients"
	"github.com/yuno/zafari-checkout/config"
	"github.com/yuno/zafari-checkout/controllers"
	mw "github.com/yuno/zafari-checkout/middleware"
	"github.com/yuno/zafari-checkout/routers"
	"github.com/yuno/zafari-checkout/services"
)

func Start(cfg *config.Config) {
	e := echo.New()
	e.HideBanner = true

	// Middleware
	e.Use(mw.Recovery())
	e.Use(mw.CORS())
	e.Use(mw.RequestLogger())

	// Dependencies
	fxClient := clients.NewFXClient(cfg.FXApiURL)
	fxCache := cache.NewFXCache(cfg.CacheTTL)

	conversionSvc := services.NewConversionService(fxClient, fxCache, cfg.DefaultMarkup)
	productSvc := services.NewProductService()
	checkoutSvc := services.NewCheckoutService(conversionSvc, cfg.SessionTTL)

	// Controllers
	ctrl := &routers.Controllers{
		Health:   controllers.NewHealthController(),
		Convert:  controllers.NewConvertController(conversionSvc),
		Products: controllers.NewProductsController(productSvc),
		Rates:    controllers.NewRatesController(conversionSvc),
		Checkout: controllers.NewCheckoutController(checkoutSvc, productSvc),
	}

	// Routes
	routers.Register(e, ctrl)

	// Graceful shutdown
	go func() {
		addr := fmt.Sprintf(":%s", cfg.Port)
		log.Printf("Starting zafari-checkout on %s", addr)
		if err := e.Start(addr); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := e.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced shutdown: %v", err)
	}
	log.Println("Server stopped")
}
