package main

import (
	"flag"
	"log/slog"
	"net/http"
	"os"

	"dns-control/internal/config"
	"dns-control/internal/dns"
	"dns-control/internal/logger"
	"dns-control/internal/server"
)

func main() {
	log := logger.New()
	cfg := config.NewServerConfig()

	flag.StringVar(&cfg.Addr, "addr", cfg.Addr, "HTTP server address")
	flag.StringVar(&cfg.ResolvPath, "resolv-path", cfg.ResolvPath, "path to resolv.conf")
	flag.Parse()

	dnsService := dns.NewFileService(cfg.ResolvPath)
	handler := server.New(dnsService, log)

	httpServer := &http.Server{
		Addr:     cfg.Addr,
		Handler:  handler,
		ErrorLog: slog.NewLogLogger(log.Handler(), slog.LevelError),
	}

	log.Info("starting DNS server", "addr", cfg.Addr, "resolv_path", cfg.ResolvPath)
	if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Error("server stopped with error", "error", err)
		os.Exit(1)
	}
}
