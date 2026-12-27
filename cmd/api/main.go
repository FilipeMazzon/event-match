// Command api starts the EventMatch HTTP API.
//
// This is the composition root: it wires the infrastructure adapters into the
// application services and exposes them over HTTP.
package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"golang.org/x/crypto/bcrypt"

	"awesomeProject/internal/application"
	"awesomeProject/internal/domain/shared"
	"awesomeProject/internal/infrastructure/eventbus"
	"awesomeProject/internal/infrastructure/memory"
	"awesomeProject/internal/infrastructure/security"
	"awesomeProject/internal/interfaces/httpapi"
	"awesomeProject/internal/seed"
)

const tokenTTL = 7 * 24 * time.Hour

type config struct {
	addr           string
	jwtSecret      string
	adminEmail     string
	adminPassword  string
	seedDemo       bool
	allowedOrigins []string
}

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	if err := run(logger); err != nil {
		logger.Error("api stopped", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	cfg, err := loadConfig(logger)
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	clock := shared.SystemClock

	// Infrastructure adapters.
	users := memory.NewUserRepository()
	hostApplications := memory.NewHostApplicationRepository()
	events := memory.NewEventRepository()
	swipes := memory.NewSwipeRepository()
	matches := memory.NewMatchRepository()
	hasher := security.NewBcryptHasher(bcrypt.DefaultCost)
	tokens, err := security.NewJWTManager(cfg.jwtSecret, tokenTTL, clock)
	if err != nil {
		return err
	}
	bus := eventbus.NewInProcess(logger)

	// Application services (use cases).
	services := httpapi.Services{
		Auth:     application.NewAuthService(users, hasher, tokens, clock, bus),
		Profiles: application.NewProfileService(users, clock, bus),
		Hosting:  application.NewHostingService(users, hostApplications, clock, bus),
		Events:   application.NewEventService(users, events, clock, bus),
		Matching: application.NewMatchingService(users, events, swipes, matches, clock, bus),
	}

	adminID, err := services.Auth.EnsureAdmin(ctx, cfg.adminEmail, cfg.adminPassword)
	if err != nil {
		return fmt.Errorf("bootstrap admin: %w", err)
	}
	logger.Info("admin account ready", "email", cfg.adminEmail)

	if cfg.seedDemo {
		err := seed.Demo(ctx, seed.Services{
			Auth:     services.Auth,
			Profiles: services.Profiles,
			Hosting:  services.Hosting,
			Events:   services.Events,
			Matching: services.Matching,
		}, adminID, clock.Now())
		if err != nil {
			return fmt.Errorf("seed demo data: %w", err)
		}
		logger.Info("demo data loaded", "login", seed.DemoLogin, "password", seed.DemoPassword)
	}

	server := &http.Server{
		Addr:              cfg.addr,
		Handler:           httpapi.NewRouter(services, tokens, httpapi.Config{AllowedOrigins: cfg.allowedOrigins, Logger: logger}),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serverErr := make(chan error, 1)
	go func() {
		logger.Info("API listening", "addr", cfg.addr)
		serverErr <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErr:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
	}

	logger.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return server.Shutdown(shutdownCtx)
}

func loadConfig(logger *slog.Logger) (config, error) {
	seedDemo, err := strconv.ParseBool(envOr("SEED_DEMO", "true"))
	if err != nil {
		return config{}, fmt.Errorf("SEED_DEMO must be true or false: %w", err)
	}
	cfg := config{
		addr:          envOr("HTTP_ADDR", ":8080"),
		jwtSecret:     os.Getenv("JWT_SECRET"),
		adminEmail:    envOr("ADMIN_EMAIL", "admin@eventmatch.local"),
		adminPassword: os.Getenv("ADMIN_PASSWORD"),
		seedDemo:      seedDemo,
	}
	for _, origin := range strings.Split(envOr("CORS_ALLOWED_ORIGINS", "http://localhost:3000"), ",") {
		if origin = strings.TrimSpace(origin); origin != "" {
			cfg.allowedOrigins = append(cfg.allowedOrigins, origin)
		}
	}

	if cfg.jwtSecret == "" {
		secret := make([]byte, 32)
		if _, err := rand.Read(secret); err != nil {
			return config{}, fmt.Errorf("generate jwt secret: %w", err)
		}
		cfg.jwtSecret = hex.EncodeToString(secret)
		logger.Warn("JWT_SECRET is not set: using a random secret, sessions end when the API restarts")
	}
	if cfg.adminPassword == "" {
		cfg.adminPassword = "admin12345"
		logger.Warn("ADMIN_PASSWORD is not set: using the development default",
			"email", cfg.adminEmail, "password", cfg.adminPassword)
	}
	return cfg, nil
}

func envOr(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && strings.TrimSpace(v) != "" {
		return strings.TrimSpace(v)
	}
	return fallback
}
