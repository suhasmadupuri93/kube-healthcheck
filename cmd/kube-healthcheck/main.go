package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/suhasmadupuri93/kube-healthcheck/internal/checks"
	"github.com/suhasmadupuri93/kube-healthcheck/internal/k8s"
	"github.com/suhasmadupuri93/kube-healthcheck/internal/server"
)

func main() {
	addr := ":" + getenv("PORT", "8082")
	namespace := os.Getenv("WATCH_NAMESPACE") // empty = all namespaces
	interval := durationOr("CHECK_INTERVAL", 30*time.Second)

	client, err := k8s.NewClient()
	if err != nil {
		log.Fatalf("k8s client: %v", err)
	}

	checkList := []checks.Check{
		checks.NewPodCheck(client, namespace),
		checks.NewNodeCheck(client),
		checks.NewDeploymentCheck(client, namespace),
	}

	srv := server.New(checkList)

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	go srv.RunLoop(ctx, interval)

	httpSrv := &http.Server{
		Addr:              addr,
		Handler:           srv.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("kube-healthcheck on http://localhost%s (namespace=%q, interval=%s)", addr, namespace, interval)
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("http server: %v", err)
		}
	}()

	<-ctx.Done()
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()
	_ = httpSrv.Shutdown(shutdownCtx)
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func durationOr(k string, def time.Duration) time.Duration {
	if v := os.Getenv(k); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return def
}
