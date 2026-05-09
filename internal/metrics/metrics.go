package metrics

import (
	"github.com/prometheus/client_golang/prometheus"

	"github.com/suhasmadupuri93/kube-healthcheck/internal/checks"
)

type Metrics struct {
	IssuesTotal     *prometheus.GaugeVec
	CheckDuration   prometheus.Histogram
	LastSuccessTime prometheus.Gauge
}

func New(reg prometheus.Registerer) *Metrics {
	m := &Metrics{
		IssuesTotal: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "kube_healthcheck_issues_total",
			Help: "Number of currently-detected issues, by check and severity.",
		}, []string{"check", "severity"}),
		CheckDuration: prometheus.NewHistogram(prometheus.HistogramOpts{
			Name:    "kube_healthcheck_run_duration_seconds",
			Help:    "End-to-end duration of a check run.",
			Buckets: prometheus.DefBuckets,
		}),
		LastSuccessTime: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "kube_healthcheck_last_success_timestamp_seconds",
			Help: "Unix timestamp of the last successful check run.",
		}),
	}

	reg.MustRegister(m.IssuesTotal, m.CheckDuration, m.LastSuccessTime)
	return m
}

func (m *Metrics) Update(report checks.Report) {
	m.IssuesTotal.Reset()
	for _, iss := range report.Issues {
		m.IssuesTotal.WithLabelValues(iss.Resource, string(iss.Severity)).Inc()
	}
	m.CheckDuration.Observe(float64(report.DurationMS) / 1000.0)
	m.LastSuccessTime.SetToCurrentTime()
}
