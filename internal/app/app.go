package app

import (
	"fmt"
	"net/http"

	"go.uber.org/zap"

	"github.com/ary21/golang-starter/configs"
	"github.com/ary21/golang-starter/internal/auth"
	"github.com/ary21/golang-starter/internal/customer"
	"github.com/ary21/golang-starter/internal/database"
	"github.com/ary21/golang-starter/internal/warehouse"
	"github.com/ary21/golang-starter/internal/user"
	"github.com/ary21/golang-starter/internal/logger"
	"github.com/ary21/golang-starter/internal/middleware"
	"github.com/ary21/golang-starter/internal/response"
	"github.com/gin-gonic/gin"
)

func Run() {
	// 1. Load config
	cfg := configs.LoadConfig()

	// 2. Initialize Logger
	logger.InitLogger()

	// 3. Initialize Database (optional for now if URL is empty)
	if cfg.DatabaseURL != "" {
		database.InitDB(cfg)
	}

	// 4. Initialize Gin
	router := gin.New()

	// 5. Global Middlewares
	router.Use(gin.Recovery())
	router.Use(middleware.RequestID())
	router.Use(middleware.RateLimit())
	router.Use(middleware.Logger())
	router.Use(middleware.CORS())

	// 6. Auth Setup
	authRepo := auth.NewRepository(database.DB)
	authSvc := auth.NewService(authRepo, cfg)
	authHandler := auth.NewHandler(authSvc)

	// 7. User Setup
	userRepo := user.NewRepository(database.DB)
	userSvc := user.NewService(userRepo)
	userHandler := user.NewHandler(userSvc)

	// 8. Customer Setup
	customerRepo := customer.NewRepository(database.DB)
	customerSvc := customer.NewService(customerRepo)
	customerHandler := customer.NewHandler(customerSvc)

	// 9. Warehouse Setup
	warehouseRepo := warehouse.NewRepository(database.DB)
	warehouseSvc := warehouse.NewService(warehouseRepo)
	warehouseHandler := warehouse.NewHandler(warehouseSvc)

	// 10. Routes Setup
	setupRoutes(router, cfg, authHandler, userHandler, customerHandler, warehouseHandler)

	// 7. Start Server
	addr := fmt.Sprintf(":%s", cfg.AppPort)
	logger.Log.Info("Server starting", zap.String("addr", addr))
	if err := router.Run(addr); err != nil {
		logger.Log.Fatal("Failed to start server", zap.Error(err))
	}
}

func setupRoutes(router *gin.Engine, cfg *configs.Config, authHandler *auth.Handler, userHandler *user.Handler, customerHandler *customer.Handler, warehouseHandler *warehouse.Handler) {
	authMiddleware := middleware.Auth(cfg)

	api := router.Group("/api/v1")
	{
		api.GET("/health", func(c *gin.Context) {
			response.Success(c, http.StatusOK, "Server is running smoothly", gin.H{"status": "UP"}, nil)
		})

		auth.RegisterRoutes(api, authHandler, authMiddleware)
		user.RegisterRoutes(api, userHandler, authMiddleware)
		customer.RegisterRoutes(api, customerHandler, authMiddleware)
		warehouse.RegisterRoutes(api, warehouseHandler, authMiddleware)
	}

	// Basic route
	router.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Welcome to Admin Dashboard API",
		})
	})
}
