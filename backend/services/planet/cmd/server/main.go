package main

import (
	"fmt"
	"log"
	"planet/internal/client"
	"planet/internal/config"
	"planet/internal/database"
	"planet/internal/handler"
	"planet/internal/repository"
	"planet/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	db, err := database.Connect(&cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	if err := database.Migrate(db); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	userRepo := repository.NewUserRepository(db)
	txRepo := repository.NewTransactionRepository(db)
	qrRepo := repository.NewQRScanRepository(db)
	donationRepo := repository.NewDonationRepository(db)
	purchaseRepo := repository.NewPurchaseRepository(db)

	vkClient := client.NewVKStubClient(cfg.VKStub.URL)
	ecoServicesClient := client.NewEcoServicesClient(cfg.EcoServices.URL)

	levelService := service.NewLevelService(userRepo, txRepo, db)
	userService := service.NewUserService(userRepo, donationRepo, levelService)
	qrService := service.NewQRService(qrRepo, userRepo, txRepo, levelService, &cfg.Points, db)
	statsService := service.NewStatsService(userRepo, txRepo, donationRepo)
	leaderboardService := service.NewLeaderboardService(userRepo)
	charityService := service.NewCharityService(vkClient, userRepo, donationRepo, txRepo, levelService, db)
	purchaseService := service.NewPurchaseService(vkClient, userRepo, purchaseRepo, txRepo, db)

	userHandler := handler.NewUserHandler(userService)
	qrHandler := handler.NewQRHandler(qrService, userService)
	statsHandler := handler.NewStatsHandler(statsService)
	leaderboardHandler := handler.NewLeaderboardHandler(leaderboardService)
	charityHandler := handler.NewCharityHandler(charityService, userService)
	purchaseHandler := handler.NewPurchaseHandler(purchaseService, userService)
	fandomatHandler := handler.NewFandomatHandler(ecoServicesClient)

	router := gin.Default()

	router.Use(corsMiddleware())

	api := router.Group("/api/v1")
	{
		api.GET("/health", func(c *gin.Context) {
			c.JSON(200, gin.H{"status": "ok"})
		})

		users := api.Group("/users")
		{
			users.POST("", userHandler.CreateUser)
			users.GET("/:user_id", userHandler.GetProfile)
			users.GET("/:user_id/profile/extended", userHandler.GetExtendedProfile)
			users.POST("/:user_id/qr/scan", qrHandler.ScanQR)
			users.POST("/:user_id/donate", charityHandler.Donate)
			users.POST("/:user_id/purchase", purchaseHandler.PurchaseSubscription)
			users.POST("/:user_id/topup", charityHandler.TopUpCharityBalance)
		}

		api.GET("/stats", statsHandler.GetGlobalStats)
		api.GET("/leaderboard", leaderboardHandler.GetLeaderboard)

		funds := api.Group("/funds")
		{
			funds.GET("", charityHandler.GetFunds)
			funds.GET("/:fund_id", charityHandler.GetFund)
		}

		api.GET("/fandomats", fandomatHandler.GetFandomats)
	}

	addr := fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port)
	log.Printf("Starting server on %s", addr)
	if err := router.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")
		
		if origin != "" {
			c.Writer.Header().Set("Access-Control-Allow-Origin", origin)
		} else {
			c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		}
		
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE, PATCH")
		c.Writer.Header().Set("Access-Control-Allow-Private-Network", "true")
		c.Writer.Header().Set("Access-Control-Max-Age", "86400")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}


