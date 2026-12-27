package main

import (
	"flag"
	"fmt"
	"log/slog"
	"os"
	"runtime/debug"
	"sync"

	"github.com/mattix1710/budget-sync/assets"
	"github.com/mattix1710/budget-sync/internal/env"
	"github.com/mattix1710/budget-sync/internal/response"
	"github.com/mattix1710/budget-sync/internal/version"

	"github.com/lmittmann/tint"
)

func main() {
	logger := slog.New(tint.NewTextHandler(os.Stdout, &tint.Options{Level: slog.LevelDebug}))

	err := run(logger)
	if err != nil {
		trace := string(debug.Stack())
		logger.Error(err.Error(), "trace", trace)
		os.Exit(1)
	}
}

type config struct {
	baseURL  string
	httpPort int
}

type application struct {
	config config
	html   *response.HTMLRenderer
	logger *slog.Logger
	wg     sync.WaitGroup
}

func run(logger *slog.Logger) error {
	var cfg config

	cfg.baseURL = env.GetString("BASE_URL", "http://localhost:5599")
	cfg.httpPort = env.GetInt("HTTP_PORT", 5599)

	showVersion := flag.Bool("version", false, "display version and exit")

	flag.Parse()

	if *showVersion {
		fmt.Printf("version: %s\n", version.Get())
		return nil
	}

	htmlRenderer, err := response.NewHTMLRenderer(assets.HTMLFiles, "base.tmpl", "components/*.tmpl")
	if err != nil {
		return err
	}

	app := &application{
		config: cfg,
		html:   htmlRenderer,
		logger: logger,
	}

	return app.serveHTTP()
}
