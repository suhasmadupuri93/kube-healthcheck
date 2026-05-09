package checks

import (
	"context"
	"time"
)

type Severity string

const (
	SeverityOK       Severity = "ok"
	SeverityWarning  Severity = "warning"
	SeverityCritical Severity = "critical"
)

// Issue is a single health problem found by a Check.
type Issue struct {
	Resource  string    `json:"resource"`
	Namespace string    `json:"namespace,omitempty"`
	Name      string    `json:"name"`
	Severity  Severity  `json:"severity"`
	Reason    string    `json:"reason"`
	Detail    string    `json:"detail,omitempty"`
	FoundAt   time.Time `json:"found_at"`
}

// Check returns issues for a single resource type.
type Check interface {
	Name() string
	Run(ctx context.Context) ([]Issue, error)
}

// Report is the output of running every registered check.
type Report struct {
	GeneratedAt   time.Time `json:"generated_at"`
	DurationMS    int64     `json:"duration_ms"`
	TotalIssues   int       `json:"total_issues"`
	BySeverity    map[Severity]int `json:"by_severity"`
	ByCheck       map[string]int   `json:"by_check"`
	Issues        []Issue   `json:"issues"`
}

// Run executes every check and aggregates issues.
func Run(ctx context.Context, checks []Check) Report {
	start := time.Now()
	report := Report{
		GeneratedAt: start,
		BySeverity:  make(map[Severity]int),
		ByCheck:     make(map[string]int),
	}

	for _, c := range checks {
		issues, err := c.Run(ctx)
		if err != nil {
			report.Issues = append(report.Issues, Issue{
				Resource: c.Name(),
				Severity: SeverityCritical,
				Reason:   "check_failed",
				Detail:   err.Error(),
				FoundAt:  time.Now(),
			})
			continue
		}
		for _, iss := range issues {
			report.Issues = append(report.Issues, iss)
			report.BySeverity[iss.Severity]++
			report.ByCheck[c.Name()]++
		}
	}

	report.TotalIssues = len(report.Issues)
	report.DurationMS = time.Since(start).Milliseconds()
	return report
}
