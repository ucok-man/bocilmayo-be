package main

import (
	"context"
	"database/sql"
	"log"
	"log/slog"
	"os"
	"strings"
	"sync"
	"time"

	_ "github.com/jackc/pgx/stdlib"
	"github.com/ucok-man/bocilmayo-backend/internal/data"
	"github.com/ucok-man/bocilmayo-backend/internal/digiflazz"
	"github.com/ucok-man/bocilmayo-backend/internal/duitku"
	"github.com/ucok-man/bocilmayo-backend/internal/fonnte"
	"github.com/ucok-man/bocilmayo-backend/internal/r2storage"
)

const VERSION = "1.0.0"

// @title           Bocilmayo API
// @version         1.0
// @description     Bocilmayo backend service API
// @host            localhost:8080
// @BasePath        /api/v1
// @schemes         http https
//
// @securityDefinitions.apikey BearerAuth
// @in              header
// @name            Authorization
// @description     Type "Bearer" followed by a space and the token.

type application struct {
	config    Config
	logger    *slog.Logger
	models    *data.Models
	duitku    *duitku.Client
	fonnte    *fonnte.FonnteClient
	storage   *r2storage.Storage
	templates *templateWrapper
	provider  struct {
		digiflazz *digiflazz.Client
	}
	wg sync.WaitGroup
}

func main() {
	cfg, err := NewConfig()
	if err != nil {
		log.Fatal(err)
	}

	var handler slog.Handler
	if cfg.Env == "production" {
		handler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo, AddSource: true})
	} else {
		handler = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug, AddSource: true})
	}
	logger := slog.New(handler)
	slog.SetDefault(logger)

	db, err := openDB(cfg)
	if err != nil {
		logger.Error("failed connecting to database", "err", err)
		os.Exit(1)
	}
	defer db.Close()

	templateWrap, err := newTemplateWrapper()
	if err != nil {
		logger.Error("failed to initialize message templates", "error", err)
		os.Exit(1)
	}

	app := &application{
		config:    cfg,
		logger:    logger,
		models:    data.NewModels(db),
		duitku:    mustNewDuitkuClient(cfg),
		fonnte:    fonnte.New(cfg.Fonnte.Tokens),
		templates: templateWrap,
		storage: r2storage.New(r2storage.Config{
			AccountID:       cfg.R2.AccountID,
			AccessKeyID:     cfg.R2.AccessKeyID,
			SecretAccessKey: cfg.R2.SecretAccessKey,
			BucketName:      cfg.R2.BucketName,
			PublicURL:       cfg.R2.PublicURL,
		}),
	}
	app.provider.digiflazz = mustNewDigiflazzClient(cfg)

	err = app.serve()
	if err != nil {
		logger.Error("server has error occurred", "error", err)
		os.Exit(1)
	}
}

func mustNewDuitkuClient(cfg Config) *duitku.Client {
	client, err := duitku.New(duitku.Config{
		MerchantCode: cfg.Duitku.MerchantCode,
		APIKey:       cfg.Duitku.APIKey,
		BaseURL:      resolveDuitkuBaseURL(cfg),
	})
	if err != nil {
		log.Fatal(err)
	}

	return client
}

func mustNewDigiflazzClient(cfg Config) *digiflazz.Client {
	client, err := digiflazz.New(digiflazz.Config{
		Username:      cfg.Digiflazz.Username,
		APIKey:        cfg.Digiflazz.APIKey,
		WebhookSecret: cfg.Digiflazz.WebhookSecret,
	})
	if err != nil {
		log.Fatal(err)
	}

	return client
}

func resolveDuitkuBaseURL(cfg Config) string {
	baseURL := strings.TrimSpace(cfg.Duitku.BaseURL)
	if baseURL != "" {
		return baseURL
	}

	if cfg.Env == "production" {
		return duitku.ProductionBaseURL
	}

	return duitku.SandboxBaseURL
}

func openDB(cfg Config) (*sql.DB, error) {
	db, err := sql.Open("pgx", cfg.Database.Dsn)
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(cfg.Database.MaxOpenConn)
	db.SetMaxIdleConns(cfg.Database.MaxIdleConn)
	db.SetConnMaxIdleTime(cfg.Database.MaxIdleTime)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = db.PingContext(ctx)
	if err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}
