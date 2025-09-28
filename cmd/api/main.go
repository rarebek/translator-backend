package main

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/jackc/pgx/v5"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/rs/zerolog"

	"myapp/api/router"
	"myapp/config"
	"myapp/docs"
	"myapp/internal/cache"
	"myapp/util/logger"
	"myapp/util/validator"
)

const fmtDBString = "postgres://%s:%s@%s:%d/%s?sslmode=disable"

// @title			VOICEAPP API
// @version		1.0
// @description	VoiceAPP apilari uchun dokumentatsiya
// @BasePath		/v1
// @securityDefinitions.apikey	ApiKeyAuth
// @in							header
// @name						Authorization
// @description				Type "Bearer" followed by a space and JWT token.
func main() {
	c := config.New()
	l := logger.New(c.Server.Debug)
	v := validator.New()

	docs.SwaggerInfo.Host = fmt.Sprintf("%s:%s", c.Server.Host, strconv.Itoa(c.Server.Port))

	dbString := fmt.Sprintf(fmtDBString, c.DB.Username, url.QueryEscape(c.DB.Password), c.DB.Host, c.DB.Port, c.DB.DBName)
	db, err := pgx.Connect(context.Background(), dbString)
	if err != nil {
		l.Fatal().Err(err).Msg("DB connection start failure")
		return
	}

	// Run database migrations
	if err := runMigrations(c, l); err != nil {
		l.Fatal().Err(err).Msg("Database migration failure")
		return
	}

	// Initialize cache client
	cacheClient, err := cache.NewClient(&c.Cache)
	if err != nil {
		l.Fatal().Err(err).Msg("Cache connection start failure")
		return
	}

	// Test cache connectivity
	if err := cacheClient.Ping(context.Background()); err != nil {
		l.Fatal().Err(err).Msg("Cache ping failure")
		return
	}
	l.Info().Msg("Cache connection established successfully")

	r := router.New(l, v, db, cacheClient)

	s := &http.Server{
		Addr:         fmt.Sprintf(":%d", c.Server.Port),
		Handler:      r,
		ReadTimeout:  c.Server.TimeoutRead,
		WriteTimeout: c.Server.TimeoutWrite,
		IdleTimeout:  c.Server.TimeoutIdle,
	}

	closed := make(chan struct{})
	go func() {
		sigint := make(chan os.Signal, 1)
		signal.Notify(sigint, os.Interrupt, syscall.SIGTERM)
		<-sigint

		l.Info().Msgf("Shutting down server %v", s.Addr)

		ctx, cancel := context.WithTimeout(context.Background(), c.Server.TimeoutIdle)
		defer cancel()

		if err := s.Shutdown(ctx); err != nil {
			l.Error().Err(err).Msg("Server shutdown failure")
		}

		if err = db.Close(context.Background()); err != nil {
			l.Error().Err(err).Msg("DB connection closing failure")
		}

		if err = cacheClient.Close(); err != nil {
			l.Error().Err(err).Msg("Cache connection closing failure")
		}

		close(closed)
	}()

	l.Info().Msgf("Starting server %v", s.Addr)
	if err := s.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		l.Fatal().Err(err).Msg("Server startup failure")
	}

	<-closed
	l.Info().Msgf("Server shutdown successfully")
}

// runMigrations executes database migrations
func runMigrations(c *config.Conf, l *zerolog.Logger) error {
	const (
		dialect     = "pgx"
		fmtDBString = "host=%s user=%s password=%s dbname=%s port=%d sslmode=disable"
	)

	dbString := fmt.Sprintf(fmtDBString, c.DB.Host, c.DB.Username, c.DB.Password, c.DB.DBName, c.DB.Port)
	db, err := goose.OpenDBWithDriver(dialect, dbString)
	if err != nil {
		return fmt.Errorf("failed to open DB for migrations: %w", err)
	}
	defer db.Close()

	l.Info().Msg("Running database migrations...")
	if err := goose.RunContext(context.Background(), "up", db, "migrations"); err != nil {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	l.Info().Msg("Database migrations completed successfully")
	return nil
}
