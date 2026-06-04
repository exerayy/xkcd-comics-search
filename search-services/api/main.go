package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"

	"github.com/exerayy/xkcd-comics-search/search-services/api/adapters/auth"
	"github.com/exerayy/xkcd-comics-search/search-services/api/adapters/rest"
	"github.com/exerayy/xkcd-comics-search/search-services/api/adapters/rest/middleware"
	"github.com/exerayy/xkcd-comics-search/search-services/api/adapters/search"
	"github.com/exerayy/xkcd-comics-search/search-services/api/adapters/update"
	"github.com/exerayy/xkcd-comics-search/search-services/api/adapters/words"
	"github.com/exerayy/xkcd-comics-search/search-services/api/config"
	"github.com/exerayy/xkcd-comics-search/search-services/api/core"
	_ "github.com/exerayy/xkcd-comics-search/search-services/api/docs"
	httpSwagger "github.com/swaggo/http-swagger"
)

// @title XKCD Comics API
// @version 1.0
// @description API для работы с комиксами XKCD
// @host localhost:28080
// @BasePath /
// @securityDefinitions.apikey TokenAuth
// @in header
// @name Authorization
// @description Введите токен в формате: "Token {ваш_токен}"

func main() {
	var configPath string
	flag.StringVar(&configPath, "config", "config.yaml", "server configuration file")
	flag.Parse()

	cfg := config.MustLoad(configPath)

	log := mustMakeLogger(cfg.LogLevel)

	log.Info("starting server")
	log.Debug("debug messages are enabled")

	authClient, err := auth.NewClient(cfg.AuthAddress, log)
	if err != nil {
		log.Error("cannot init auth adapter", "error", err)
		os.Exit(1)
	}

	wordsClient, err := words.NewClient(cfg.WordsAddress, log)
	if err != nil {
		log.Error("cannot init words adapter", "error", err)
		os.Exit(1)
	}

	updateClient, err := update.NewClient(cfg.UpdateAddress, log)
	if err != nil {
		log.Error("cannot init update adapter", "error", err)
		os.Exit(1)
	}

	searchClient, err := search.NewClient(cfg.SearchAddress, log)
	if err != nil {
		log.Error("cannot init search adapter", "error", err)
		os.Exit(1)
	}

	loginIPRateLimiter := middleware.NewIPRateLimiter(5, 5)

	mux := http.NewServeMux()

	mux.Handle("GET /metrics", rest.NewMetricsHandler())

	mux.Handle("GET /swagger/", httpSwagger.Handler(
		httpSwagger.URL("/swagger/doc.json"),
		httpSwagger.DeepLinking(true),
		httpSwagger.DocExpansion("none"),
		httpSwagger.DomID("swagger-ui"),
	))

	apiMux := http.NewServeMux()

	apiMux.Handle("GET /api/words", rest.NewWordsHandler(log, wordsClient))
	apiMux.Handle("GET /api/ping", rest.NewPingHandler(log, map[string]core.Pinger{
		"words":  wordsClient,
		"update": updateClient,
		"search": searchClient,
		"auth":   authClient,
	}))
	apiMux.Handle("POST /api/db/update", middleware.Auth(rest.NewUpdateHandler(log, updateClient), authClient, core.RoleAdmin))
	apiMux.Handle("GET /api/db/stats", rest.NewUpdateStatsHandler(log, updateClient))
	apiMux.Handle("GET /api/db/status", rest.NewUpdateStatusHandler(log, updateClient))
	apiMux.Handle("DELETE /api/db", middleware.Auth(rest.NewDropHandler(log, updateClient), authClient, core.RoleAdmin))
	apiMux.Handle("GET /api/search", middleware.Concurrency(rest.NewSearchHandler(log, searchClient), cfg.SearchConcurrency))
	apiMux.Handle("GET /api/isearch", middleware.Rate(rest.NewSearchIndexHandler(log, searchClient), cfg.SearchRate))
	apiMux.Handle("POST /api/login", loginIPRateLimiter.Middleware(rest.NewLoginHandler(log, authClient)))
	apiMux.Handle("POST /api/register", loginIPRateLimiter.Middleware(rest.NewRegisterHandler(log, authClient)))
	apiMux.Handle("POST /api/favorites", middleware.Auth(rest.NewAddToFavoritesHandler(log, searchClient), authClient, core.RoleUser))
	apiMux.Handle("DELETE /api/favorites", middleware.Auth(rest.NewRemoveFromFavoritesHandler(log, searchClient), authClient, core.RoleUser))
	apiMux.Handle("GET /api/favorites", middleware.Auth(rest.NewGetFavoritesHandler(log, searchClient), authClient, core.RoleUser))

	mux.Handle("/", middleware.WithMetrics(apiMux))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	server := http.Server{
		Addr:        cfg.HTTPConfig.Address,
		ReadTimeout: cfg.HTTPConfig.Timeout,
		Handler:     mux,
		BaseContext: func(_ net.Listener) context.Context { return ctx },
	}

	go func() {
		<-ctx.Done()
		log.Debug("shutting down server")
		if err := server.Shutdown(context.Background()); err != nil {
			log.Error("erroneous shutdown", "error", err)
		}
	}()

	log.Info("Running HTTP server",
		"address", cfg.HTTPConfig.Address,
		"swagger_ui", "http://localhost"+cfg.HTTPConfig.Address+"/swagger/index.html",
		"search_concurrency", cfg.SearchConcurrency,
		"search_rate", cfg.SearchRate,
	)
	if err := server.ListenAndServe(); err != nil {
		if !errors.Is(err, http.ErrServerClosed) {
			log.Error("server closed unexpectedly", "error", err)
			return
		}
	}
}

func mustMakeLogger(logLevel string) *slog.Logger {
	var level slog.Level
	switch logLevel {
	case "DEBUG":
		level = slog.LevelDebug
	case "INFO":
		level = slog.LevelInfo
	case "ERROR":
		level = slog.LevelError
	default:
		panic("unknown log level: " + logLevel)
	}
	handler := slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level, AddSource: true})
	return slog.New(handler)
}
