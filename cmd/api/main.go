package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/esuEdu/whatsapp-food-bot/internal/config"
	"github.com/esuEdu/whatsapp-food-bot/internal/handler"
	"github.com/esuEdu/whatsapp-food-bot/internal/repository"
	"github.com/esuEdu/whatsapp-food-bot/internal/service"
	"github.com/esuEdu/whatsapp-food-bot/internal/whatsapp"
)

func main() {
	if err := run(); err != nil {
		log.Println(err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}

	pool, err := pgxpool.New(context.Background(), cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("db: %w", err)
	}
	defer pool.Close()

	if err := pool.Ping(context.Background()); err != nil {
		return fmt.Errorf("db ping: %w", err)
	}

	// Repositories
	customers := repository.NewCustomerRepository(pool)
	menu := repository.NewMenuRepository(pool)
	orders := repository.NewOrderRepository(pool)

	// WhatsApp client + bot service
	waClient := whatsapp.NewClient(cfg.WhatsAppToken, cfg.WhatsAppPhoneNumberID)
	bot := service.NewBotService(waClient, customers, menu, orders)

	// Handlers
	webhookHandler := handler.NewWebhookHandler(cfg.WebhookVerifyToken, bot)
	healthHandler := handler.NewHealthHandler(pool)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", healthHandler.Check)
	mux.HandleFunc("GET /webhook", webhookHandler.Verify)
	mux.HandleFunc("POST /webhook", webhookHandler.Receive)

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Printf("listening on :%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("server error: %v", err)
		}
	}()

	<-quit
	log.Println("shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	return srv.Shutdown(ctx)
}
