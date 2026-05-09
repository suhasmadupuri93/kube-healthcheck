package checks

import (
	"context"
	"fmt"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

// PodCheck flags pods that are not Running/Ready, are crash-looping, or have
// excessive restart counts.
type PodCheck struct {
	Client          kubernetes.Interface
	Namespace       string
	RestartThreshold int32
}

func NewPodCheck(c kubernetes.Interface, ns string) *PodCheck {
	return &PodCheck{Client: c, Namespace: ns, RestartThreshold: 5}
}

func (p *PodCheck) Name() string { return "pods" }

func (p *PodCheck) Run(ctx context.Context) ([]Issue, error) {
	pods, err := p.Client.CoreV1().Pods(p.Namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("listing pods: %w", err)
	}

	now := time.Now()
	var issues []Issue
	for _, pod := range pods.Items {
		issues = append(issues, p.evaluate(pod, now)...)
	}
	return issues, nil
}

func (p *PodCheck) evaluate(pod corev1.Pod, now time.Time) []Issue {
	var issues []Issue

	// Phase check.
	switch pod.Status.Phase {
	case corev1.PodFailed:
		issues = append(issues, Issue{
			Resource: "pod", Namespace: pod.Namespace, Name: pod.Name,
			Severity: SeverityCritical, Reason: "pod_failed",
			Detail: pod.Status.Message, FoundAt: now,
		})
	case corev1.PodPending:
		// Pending is only a problem if it's been pending a while.
		if !pod.CreationTimestamp.IsZero() && now.Sub(pod.CreationTimestamp.Time) > 5*time.Minute {
			issues = append(issues, Issue{
				Resource: "pod", Namespace: pod.Namespace, Name: pod.Name,
				Severity: SeverityWarning, Reason: "pod_pending_too_long",
				Detail: fmt.Sprintf("pending for %s", now.Sub(pod.CreationTimestamp.Time).Round(time.Second)),
				FoundAt: now,
			})
		}
	}

	for _, cs := range pod.Status.ContainerStatuses {
		if cs.RestartCount >= p.RestartThreshold {
			issues = append(issues, Issue{
				Resource: "pod", Namespace: pod.Namespace, Name: pod.Name,
				Severity: SeverityWarning, Reason: "high_restart_count",
				Detail: fmt.Sprintf("container %s restarted %d times", cs.Name, cs.RestartCount),
				FoundAt: now,
			})
		}
		if cs.State.Waiting != nil && cs.State.Waiting.Reason == "CrashLoopBackOff" {
			issues = append(issues, Issue{
				Resource: "pod", Namespace: pod.Namespace, Name: pod.Name,
				Severity: SeverityCritical, Reason: "crash_loop_backoff",
				Detail: fmt.Sprintf("container %s in CrashLoopBackOff", cs.Name),
				FoundAt: now,
			})
		}
	}

	return issues
}
