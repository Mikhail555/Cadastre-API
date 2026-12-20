package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	"cadastre/internal/config"
	"cadastre/internal/database"
	"cadastre/internal/repository"
	"cadastre/internal/routes"
	"cadastre/internal/services"
)

func main() {
	c, e := config.Load()
	if e != nil {
		log.Fatal().Msg(e.Error())
	}
	level, e := zerolog.ParseLevel(c.Level)
	if e != nil {
		log.Fatal().Msg("Проверьте LOG_LEVEL")
	}
	zerolog.SetGlobalLevel(level)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	db, e := database.Open(ctx, c)
	cancel()
	if e != nil {
		log.Fatal().Str("cause", fmt.Sprintf("%T", e)).Msg("Ошибка подключения или миграций PostgreSQL. Проверьте DATABASE_URL, права и наличие отдельной базы")
	}
	defer db.Close()
	log.Info().Msg("PostgreSQL подключён, миграции применены")
	router := routes.New(services.Service{Store: repository.Store{Pool: db}, Config: c})
	srv := http.Server{Addr: c.Host + ":" + c.Port, Handler: router, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 20 * time.Second, WriteTimeout: 45 * time.Second, IdleTimeout: 60 * time.Second}
	done, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-done.Done()
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		srv.Shutdown(ctx)
	}()
	log.Info().Str("port", c.Port).Msg("Запуск Cadastre API")
	if e = srv.ListenAndServe(); e != nil && e != http.ErrServerClosed {
		log.Fatal().Msg("Порт недоступен")
	}
}
