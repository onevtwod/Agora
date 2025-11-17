package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "agora/backend/docs" // Swagger documentation
	"agora/backend/internal/config"
	"agora/backend/internal/database"
	"agora/backend/internal/handler"
	"agora/backend/internal/logger"
	"agora/backend/internal/middleware"
	"agora/backend/internal/repository"
	"agora/backend/internal/service"
	"agora/backend/internal/worker"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.uber.org/zap"
)

// @title           Agora E-Commerce API
// @version         1.0
// @description     Agora is a modern e-commerce platform enabling seamless online shopping with cryptocurrency payments. Features include product catalog management, order processing, seller dashboards, and real-time crypto exchange rates. Built for buyers and sellers with support for Bitcoin, Ethereum, and USDT transactions.
// @termsOfService  https://agora/terms

// @contact.name   API Support
// @contact.url    https://agora/support
// @contact.email  support@agora

// @license.name  MIT
// @license.url   https://opensource.org/licenses/MIT

// @host      localhost:8080
// @BasePath  /api/v1

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.

// @tag.name Products
// @tag.description Product management endpoints

// @tag.name Categories
// @tag.description Category management endpoints

// @tag.name Orders
// @tag.description Order management endpoints

// @tag.name Reviews
// @tag.description Review management endpoints

// @tag.name Payments
// @tag.description Payment processing endpoints

// @tag.name Upload
// @tag.description File upload endpoints

// @tag.name Seller
// @tag.description Seller-specific endpoints

// @tag.name Notifications
// @tag.description Notification management endpoints

func main() {
	// Load configuration
	cfg, err := config.LoadConfig("./configs")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		log.Fatalf("Invalid configuration: %v", err)
	}

	// Initialize structured logger
	if err := logger.InitLogger(cfg.Server.Environment); err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}
	defer logger.Sync()

	logger.Logger.Info("Starting application",
		zap.String("environment", cfg.Server.Environment),
		zap.String("port", cfg.Server.Port),
	)

	// Connect to database
	if err := database.Connect(&cfg.Database); err != nil {
		logger.Logger.Fatal("Failed to connect to database", zap.Error(err))
	}
	defer database.Close()

	// Run migrations
	if err := database.RunMigrations("./migrations"); err != nil {
		logger.Logger.Warn("Migration error", zap.Error(err))
	}

	// Seed dummy data for local/dev environments
	if cfg.Server.Environment != "production" {
		if err := database.SeedDummyData(); err != nil {
			logger.Logger.Warn("Failed to seed dummy data", zap.Error(err))
		}
	}

	// Initialize services
	exchangeService := service.NewExchangeService(&cfg.CoinGecko)
	uploadService, err := service.NewUploadService(&cfg.CloudStorage)
	if err != nil {
		log.Fatalf("Failed to initialize upload service: %v", err)
	}
	paymentService, err := service.NewPaymentService(&cfg.Blockchain)
	if err != nil {
		log.Fatalf("Failed to initialize payment service: %v", err)
	}

	// Initialize notification services
	var notificationService *service.NotificationService
	var workerPool *worker.NotificationWorkerPool
	var wsService *service.WebSocketService

	if cfg.Notification.WebSocket.Enabled || cfg.Notification.FCM.ServerKey != "" || cfg.Notification.SES.Region != "" || cfg.Notification.SNS.Region != "" {
		// Initialize notification repositories
		notifRepo := repository.NewNotificationRepository()
		prefRepo := repository.NewNotificationPreferenceRepository()
		deviceRepo := repository.NewDeviceTokenRepository()

		// Initialize channel-specific services
		var pushService *service.PushNotificationService
		if cfg.Notification.FCM.ServerKey != "" {
			pushService, err = service.NewPushNotificationService(&cfg.Notification.FCM, deviceRepo)
			if err != nil {
				logger.Logger.Warn("Failed to initialize push notification service", zap.Error(err))
			}
		}

		var emailService *service.EmailService
		if cfg.Notification.SES.Region != "" {
			emailService, err = service.NewEmailService(&cfg.Notification.SES)
			if err != nil {
				logger.Logger.Warn("Failed to initialize email service", zap.Error(err))
			}
		}

		var smsService *service.SMSService
		if cfg.Notification.SNS.Region != "" {
			smsService, err = service.NewSMSService(&cfg.Notification.SNS)
			if err != nil {
				logger.Logger.Warn("Failed to initialize SMS service", zap.Error(err))
			}
		}

		if cfg.Notification.WebSocket.Enabled {
			wsService = service.NewWebSocketService(notifRepo, logger.Logger)
		}

		// Initialize queue
		queueSize := 1000
		maxRetries := cfg.Notification.Queue.RetryAttempts
		if maxRetries == 0 {
			maxRetries = 3
		}
		queue := service.NewNotificationQueueService(queueSize, maxRetries)

		// Initialize main notification service
		notificationService = service.NewNotificationService(
			notifRepo,
			prefRepo,
			pushService,
			emailService,
			smsService,
			wsService,
			queue,
		)

		// Initialize worker pool
		workerCount := cfg.Notification.Queue.WorkerCount
		if workerCount == 0 {
			workerCount = 5
		}
		workerPool = worker.NewNotificationWorkerPool(notificationService, queue, workerCount, logger.Logger)
		workerPool.Start()
		logger.Logger.Info("Notification worker pool started", zap.Int("workers", workerCount))
	}

	// Initialize handlers
	productHandler := handler.NewProductHandler(exchangeService)
	categoryHandler := handler.NewCategoryHandler()
	reviewHandler := handler.NewReviewHandler(notificationService)
	orderHandler := handler.NewOrderHandler(paymentService, exchangeService, notificationService)
	uploadHandler := handler.NewUploadHandler(uploadService)
	paymentHandler := handler.NewPaymentHandler(paymentService, exchangeService, notificationService)
	sellerHandler := handler.NewSellerHandler(notificationService)

	// Initialize notification handlers
	notificationHandler := handler.NewNotificationHandler()
	preferenceHandler := handler.NewNotificationPreferenceHandler()
	deviceTokenHandler := handler.NewDeviceTokenHandler()
	var wsHandler *handler.WebSocketHandler
	if cfg.Notification.WebSocket.Enabled && wsService != nil {
		wsHandler = handler.NewWebSocketHandler(wsService, logger.Logger)
	}

	// Setup router
	if cfg.Server.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()

	// Core middleware (order matters)
	router.Use(middleware.RequestIDMiddleware())
	router.Use(middleware.LoggingMiddleware())
	router.Use(gin.Recovery())
	router.Use(middleware.SetupCORS())
	router.Use(middleware.ErrorHandler())
	router.Use(middleware.MetricsMiddleware())
	router.Use(middleware.RateLimitMiddleware())

	// Health check handler
	healthHandler := handler.NewHealthHandler()
	router.GET("/health", healthHandler.HealthCheck)
	router.GET("/ready", healthHandler.ReadinessCheck)
	router.GET("/live", healthHandler.LivenessCheck)

	// Prometheus metrics endpoint
	router.GET("/metrics", gin.WrapH(promhttp.Handler()))

	// Swagger documentation
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// API routes with versioning
	v1 := router.Group("/api/v1")
	{
		// Apply pagination validation middleware to list endpoints
		v1.Use(middleware.ValidatePagination())
		// Products
		v1.GET("/products", productHandler.ListProducts)
		v1.GET("/products/:id", middleware.ValidateUUID("id"), productHandler.GetProduct)
		v1.GET("/products/featured", productHandler.GetFeatured)
		v1.GET("/products/new-arrivals", productHandler.GetNewArrivals)
		v1.GET("/products/bestsellers", productHandler.GetBestsellers)
		v1.GET("/products/search", productHandler.SearchProducts)
		v1.GET("/products/:id/reviews", middleware.ValidateUUID("id"), reviewHandler.GetProductReviews)

		// Categories
		v1.GET("/categories", categoryHandler.ListCategories)
		v1.GET("/categories/:slug", categoryHandler.GetCategory)
		v1.GET("/categories/:slug/products", categoryHandler.GetCategoryProducts)

		// Reviews (protected)
		v1.POST("/reviews", middleware.AuthMiddleware(cfg.JWT.Secret), reviewHandler.CreateReview)
		v1.PUT("/reviews/:id", middleware.AuthMiddleware(cfg.JWT.Secret), middleware.ValidateUUID("id"), reviewHandler.UpdateReview)
		v1.DELETE("/reviews/:id", middleware.AuthMiddleware(cfg.JWT.Secret), middleware.ValidateUUID("id"), reviewHandler.DeleteReview)
		v1.GET("/reviews/me", middleware.AuthMiddleware(cfg.JWT.Secret), reviewHandler.GetMyReviews)

		// Orders (protected)
		v1.POST("/orders", middleware.AuthMiddleware(cfg.JWT.Secret), orderHandler.CreateOrder)
		v1.GET("/orders", middleware.AuthMiddleware(cfg.JWT.Secret), orderHandler.ListOrders)
		v1.GET("/orders/:id", middleware.AuthMiddleware(cfg.JWT.Secret), middleware.ValidateUUID("id"), orderHandler.GetOrder)
		v1.POST("/orders/:id/confirm-payment", middleware.AuthMiddleware(cfg.JWT.Secret), middleware.ValidateUUID("id"), orderHandler.ConfirmPayment)
		v1.POST("/orders/:id/cancel", middleware.AuthMiddleware(cfg.JWT.Secret), middleware.ValidateUUID("id"), orderHandler.CancelOrder)

		// Payments
		v1.GET("/payments/:orderId/address", middleware.ValidateUUID("orderId"), paymentHandler.GetPaymentAddress)
		v1.POST("/payments/verify", paymentHandler.VerifyPayment)
		v1.GET("/payments/:orderId/status", middleware.ValidateUUID("orderId"), paymentHandler.GetPaymentStatus)
		v1.GET("/payments/currencies", paymentHandler.GetCurrencies)

		// Upload (protected)
		v1.POST("/upload/image", middleware.AuthMiddleware(cfg.JWT.Secret), uploadHandler.UploadImage)
		v1.POST("/upload/images", middleware.AuthMiddleware(cfg.JWT.Secret), uploadHandler.UploadImages)
		v1.DELETE("/upload/image", middleware.AuthMiddleware(cfg.JWT.Secret), uploadHandler.DeleteImage)

		// Seller endpoints (protected, seller role required)
		seller := v1.Group("/seller", middleware.AuthMiddleware(cfg.JWT.Secret), middleware.RequireRole("seller", "admin"))
		{
			seller.GET("/products", sellerHandler.ListSellerProducts)
			seller.GET("/products/:id", sellerHandler.GetSellerProduct)
			seller.POST("/products", sellerHandler.CreateSellerProduct)
			seller.PUT("/products/:id", sellerHandler.UpdateSellerProduct)
			seller.DELETE("/products/:id", sellerHandler.DeleteSellerProduct)
			seller.GET("/orders", sellerHandler.ListSellerOrders)
			seller.GET("/orders/:id", sellerHandler.GetSellerOrder)
			seller.PUT("/orders/:id/status", sellerHandler.UpdateOrderStatus)
			seller.GET("/stats", sellerHandler.GetSellerStats)
		}

		// Notifications (protected)
		notifications := v1.Group("/notifications", middleware.AuthMiddleware(cfg.JWT.Secret))
		{
			notifications.GET("", notificationHandler.ListNotifications)
			notifications.GET("/unread-count", notificationHandler.GetUnreadCount)
			notifications.GET("/:id", middleware.ValidateUUID("id"), notificationHandler.GetNotification)
			notifications.PUT("/:id/read", middleware.ValidateUUID("id"), notificationHandler.MarkAsRead)
			notifications.PUT("/read-all", notificationHandler.MarkAllAsRead)
			notifications.DELETE("/:id", middleware.ValidateUUID("id"), notificationHandler.DeleteNotification)
		}

		// Notification preferences (protected)
		preferences := v1.Group("/notification-preferences", middleware.AuthMiddleware(cfg.JWT.Secret))
		{
			preferences.GET("", preferenceHandler.GetPreferences)
			preferences.PUT("", preferenceHandler.UpdatePreferences)
			preferences.POST("/defaults", preferenceHandler.SetDefaults)
		}

		// Device tokens (protected)
		tokens := v1.Group("/device-tokens", middleware.AuthMiddleware(cfg.JWT.Secret))
		{
			tokens.POST("", deviceTokenHandler.RegisterDeviceToken)
			tokens.DELETE("/:id", middleware.ValidateUUID("id"), deviceTokenHandler.DeleteDeviceToken)
		}
	}

	// WebSocket endpoint (protected)
	if wsHandler != nil {
		router.GET(cfg.Notification.WebSocket.Path, middleware.AuthMiddleware(cfg.JWT.Secret), wsHandler.HandleWebSocket)
	}

	// Start server
	addr := fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port)
	srv := &http.Server{
		Addr:         addr,
		Handler:      router,
		ReadTimeout:  time.Duration(cfg.Server.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(cfg.Server.WriteTimeout) * time.Second,
	}

	// Graceful shutdown
	go func() {
		logger.Logger.Info("Server starting", zap.String("address", addr))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Logger.Fatal("Failed to start server", zap.Error(err))
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Logger.Info("Shutting down server...")

	// Stop worker pool
	if workerPool != nil {
		workerPool.Stop()
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Logger.Fatal("Server forced to shutdown", zap.Error(err))
	}

	logger.Logger.Info("Server exited")
}
