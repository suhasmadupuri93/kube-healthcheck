package server

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/suhasmadupuri93/kube-healthcheck/internal/checks"
	"github.com/suhasmadupuri93/kube-healthcheck/internal/metrics"
)

type Server struct {
	checks   []checks.Check
	metrics  *metrics.Metrics
	registry *prometheus.Registry

	mu     sync.RWMutex
	latest checks.Report
}

func New(checkList []checks.Check) *Server {
	reg := prometheus.NewRegistry()
	return &Server{
		checks:   checkList,
		metrics:  metrics.New(reg),
		registry: reg,
	}
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.handleHealth)
	mux.HandleFunc("GET /api/report", s.handleReport)
	mux.HandleFunc("POST /api/run", s.handleRun)
	mux.Handle("GET /metrics", promhttp.HandlerFor(s.registry, promhttp.HandlerOpts{}))
	return mux
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleReport(w http.ResponseWriter, _ *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	writeJSON(w, http.StatusOK, s.latest)
}

func (s *Server) handleRun(w http.ResponseWriter, r *http.Request) {
	report := s.RunOnce(r.Context())
	writeJSON(w, http.StatusOK, report)
}

// RunOnce executes every registered check, updates metrics, and returns the report.
func (s *Server) RunOnce(ctx context.Context) checks.Report {
	report := checks.Run(ctx, s.checks)

	s.mu.Lock()
	s.latest = report
	s.mu.Unlock()

	s.metrics.Update(report)
	return report
}

// RunLoop runs RunOnce on a ticker until ctx is cancelled.
func (s *Server) RunLoop(ctx context.Context, interval time.Duration) {
	t := time.NewTicker(interval)
	defer t.Stop()

	s.RunOnce(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			s.RunOnce(ctx)
		}
	}
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
