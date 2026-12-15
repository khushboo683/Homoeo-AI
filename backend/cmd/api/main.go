package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/homoeo-ai/backend/internal/ai"
	"github.com/homoeo-ai/backend/internal/auth"
	"github.com/homoeo-ai/backend/internal/cart"
	"github.com/homoeo-ai/backend/internal/catalog"
	"github.com/homoeo-ai/backend/internal/config"
	"github.com/homoeo-ai/backend/internal/doctor"
	"github.com/homoeo-ai/backend/internal/httpx"
	"github.com/homoeo-ai/backend/internal/orders"
	"github.com/homoeo-ai/backend/internal/prescriptions"
)

func main() {
	cfg := config.Load()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		httpx.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	st, closeStores, err := newStores(cfg)
	if err != nil {
		slog.Error("open stores", "err", err)
		os.Exit(1)
	}
	defer closeStores()
	authSvc := auth.New(st.auth, cfg.CookieSecure)
	authSvc.Routes(mux)
	catalog.Routes(mux, st.catalog)
	cart.Routes(mux)
	orders.Routes(mux)
	prescriptions.Routes(mux)
	ai.Routes(mux)
	doctor.Routes(mux)

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           httpx.Logging(httpx.CORS(cfg.CORSOrigin)(mux)),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		slog.Info("api listening", "addr", cfg.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server failed", "err", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("shutdown error", "err", err)
	}
}
