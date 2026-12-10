package main

import (
	"context"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"golang.org/x/sync/errgroup"

	"github.com/pre-deploy/bff-service/internal/config"
	"github.com/pre-deploy/bff-service/internal/domain"

	handler "github.com/pre-deploy/bff-service/internal/transport/handlers"
	httptransport "github.com/pre-deploy/bff-service/internal/transport/http"
)

type Runner interface {
	Run(ctx context.Context) error
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	var cfg, err = config.MustLoad()
	if err != nil {
		log.Fatalf("failed to parse config: %v", err)
	}

	app, err := config.NewApp(cfg.USERSERVICE)
	if err != nil {
		log.Fatalf("failed to init application config: %v", err)
	}

	httpctx := context.Background()
	httpctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	formService := domain.NewFormService()
	userHandler := handler.NewFormHandler(httpctx, formService, app)
	router := httptransport.NewRouter(logger, userHandler)
	httpServer := httptransport.NewServer(cfg.HTTP_SERVER, router, logger)

	// Сюда же можно добавить консьюмер Kafka/RabbitMQ, если он реализует Run(ctx)
	runners := []Runner{
		httpServer,
		// kafkaConsumer,
	}

	// 4. Параллельный запуск всех компонентов микросервиса
	g, gCtx := errgroup.WithContext(httpctx)
	for _, r := range runners {
		runner := r // фиксация переменной цикла (для версий Go < 1.22)
		g.Go(func() error {
			return runner.Run(gCtx)
		})
	}

	// 5. Ожидание завершения всех компонентов или критической ошибки
	if err := g.Wait(); err != nil {
		log.Println("application stopped with error", slog.Any("error", err))
		os.Exit(1)
	}

	log.Println("application exited cleanly")
}
