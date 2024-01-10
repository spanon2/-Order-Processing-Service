package main

import (
	"context"
	"fmt"
	"log"
	httpp "net/http"
	"order-service/internal/config"
	"order-service/internal/controller/http"
	"order-service/internal/repository"
	"order-service/internal/service"
	"order-service/pkg/database"
	"order-service/pkg/kafka"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"
)

func main() {
	app := fx.New(
		fx.Provide(
			config.LoadConfig,
			provideDatabasePool,
			provideKafkaProducer,
			repository.NewOrderRepository,
			service.NewOrderService,
			http.SetupRouter,
		),
		fx.Invoke(startServer),
	)

	app.Run()
}

func provideDatabasePool(lc fx.Lifecycle, cfg *config.Config) (*pgxpool.Pool, error) {
	connString := fmt.Sprintf("postgres://%s:%s@%s:%s/%s",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName)

	pool, err := database.NewPostgresPool(context.Background(), connString)
	if err != nil {
		return nil, err
	}

	lc.Append(fx.Hook{
		OnStop: func(ctx context.Context) error {
			pool.Close()
			return nil
		},
	})

	return pool, nil
}

func provideKafkaProducer(lc fx.Lifecycle, cfg *config.Config) (*kafka.Producer, error) {
	brokers := []string{cfg.KafkaURL}
	producer := kafka.NewKafkaProducer(brokers)

	lc.Append(fx.Hook{
		OnStop: func(ctx context.Context) error {
			return producer.Close()
		},
	})

	return producer, nil
}

func startServer(lc fx.Lifecycle, router *chi.Mux, cfg *config.Config) {
	server := &httpp.Server{
		Addr:    cfg.HTTPPort,
		Handler: router,
	}

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			log.Printf("Starting HTTP server on %s", cfg.HTTPPort)
			go server.ListenAndServe()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			log.Println("Stopping HTTP server")
			return server.Shutdown(ctx)
		},
	})
}
