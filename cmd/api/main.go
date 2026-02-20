package main

import (
	"context"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"
	"warehousecontrol/internal/config"
	"warehousecontrol/internal/db"
	"warehousecontrol/internal/httpapi"
	"warehousecontrol/internal/repo"
	"warehousecontrol/internal/service"
)

func main() {
	cfg := config.MustLoad()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	d := db.MustOpen(ctx, cfg.DatabaseURL)
	defer d.Close()

	r := repo.New(d)
	svc := service.New(r)

	app := httpapi.New(svc, []byte(cfg.JWTSecret), cfg.Debug)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           app.Router(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("listening on http://localhost:%s", cfg.Port)
		log.Printf("UI: http://localhost:%s/", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("http serve: %v", err)
		}
	}()

	<-ctx.Done()
	sh, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(sh)
}
