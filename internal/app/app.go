package app

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/katelinlis/NotificationService/internal/config"
	"github.com/katelinlis/NotificationService/internal/delivery/kafka"
	"github.com/katelinlis/NotificationService/internal/delivery/push"
	"github.com/katelinlis/NotificationService/internal/delivery/ws"
	"github.com/katelinlis/NotificationService/internal/domain/model"
	"github.com/katelinlis/NotificationService/internal/domain/repository"
	"github.com/katelinlis/NotificationService/internal/infra/httpclient"
	"github.com/katelinlis/NotificationService/internal/infra/postgres"
	"github.com/katelinlis/NotificationService/internal/infra/redis"
	"github.com/katelinlis/NotificationService/internal/processor"
	"github.com/katelinlis/NotificationService/utils"
)

func StartApp(ctx context.Context) {
	// Initialize the notification service
	cfg := config.Load()

	// Initialize Redis
	redisClient := redis.InitRedis(cfg.Redis.Addr)

	// Initialize WebSocket
	wsHandler := ws.InitWS(redisClient)

	// Initialize Push notifications
	pushHandler := push.InitPush()

	// Initialize Kafka consumer
	consumer := kafka.NewConsumer(cfg.Broker)

	// Initialize PostgreSQL
	postgresDB := postgres.InitPostgres(cfg.Postgres)

	// Initialize processor
	processor := processor.New(
		redisClient,
		wsHandler,
		pushHandler,
		postgresDB,
		httpclient.NewUserClient(cfg.UserServiceURL, http.DefaultClient),
	)

	// Start Kafka consumer
	go consumer.Subscribe(context.Background(), "message.created", "notification-group", processor.HandleMessageCreated)

	// Start WebSocket handlers
	go wsHandler.Read()
	go wsHandler.EmitMessages()

	// Start HTTP API server
	go func() {
		HTTPAPI(postgresDB)
	}()

	// Health check endpoint
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("✅ Notification Service is running"))
	})

	<-ctx.Done()
}

func HTTPAPI(db repository.Store) {
	mux := http.NewServeMux()

	// Health endpoint
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Pong"))
	})

	// Notifications endpoint
	mux.HandleFunc("/api/v1/notifications", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		claims, err := utils.AuthCheck(*r, w)
		if err != nil {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		notif, err := db.Notification().FindByUserID(context.Background(), int(claims.ClientID))
		if err != nil {
			log.Printf("❌ Error getting notifications: %v", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		type Output struct {
			Data        []model.MessageCreatedEvent `json:"data"`
			HasNextPage bool                        `json:"hasNextPage"`
		}

		response := Output{
			Data: notif,
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	})

	// Start server
	server := &http.Server{
		Addr:         ":3000",
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("❌ HTTP server error: %v", err)
	}
}
