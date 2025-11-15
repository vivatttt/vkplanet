package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"planet/internal/bot"
	"planet/internal/config"
	"planet/internal/database"
	"planet/internal/repository"
	"planet/internal/service"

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

	if cfg.Bot.Token == "" {
		log.Fatal("MAX_BOT_TOKEN is not set")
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

	levelService := service.NewLevelService(userRepo, txRepo, db)
	userService := service.NewUserService(userRepo, donationRepo, levelService)
	qrService := service.NewQRService(qrRepo, userRepo, txRepo, levelService, &cfg.Points, db)

	maxBot, err := bot.NewMaxBot(
		cfg.Bot.Token,
		userService,
		qrService,
	)
	if err != nil {
		log.Fatalf("Failed to create bot: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		exit := make(chan os.Signal, 1)
		signal.Notify(exit, os.Kill, os.Interrupt)
		<-exit
		log.Println("Shutting down bot...")
		cancel()
	}()

	log.Printf("Starting MAX Bot: %s", cfg.Bot.Name)
	if err := maxBot.Start(ctx); err != nil {
		log.Fatalf("Bot error: %v", err)
	}

	fmt.Println("Bot stopped")
}

