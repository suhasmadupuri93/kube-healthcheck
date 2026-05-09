package checks

import (
	"context"
	"fmt"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

// DeploymentCheck flags deployments where ready replicas don't match desired,
// or that have a Progressing=False condition (stuck rollouts).
type DeploymentCheck struct {
	Client    kubernetes.Interface
	Namespace string
}

func NewDeploymentCheck(c kubernetes.Interface, ns string) *DeploymentCheck {
	return &DeploymentCheck{Client: c, Namespace: ns}
}

func (d *DeploymentCheck) Name() string { return "deployments" }

func (d *DeploymentCheck) Run(ctx context.Context) ([]Issue, error) {
	deps, err := d.Client.AppsV1().Deployments(d.Namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("listing deployments: %w", err)
	}

	now := time.Now()
	var issues []Issue
	for _, dep := range deps.Items {
		issues = append(issues, evaluateDeployment(dep, now)...)
	}
	return issues, nil
}

func evaluateDeployment(dep appsv1.Deployment, now time.Time) []Issue {
	var issues []Issue

	desired := int32(0)
	if dep.Spec.Replicas != nil {
		desired = *dep.Spec.Replicas
	}

	if desired > 0 && dep.Status.ReadyReplicas < desired {
		sev := SeverityCritical
		if dep.Status.ReadyReplicas > 0 {
			sev = SeverityWarning
		}
		issues = append(issues, Issue{
			Resource: "deployment", Namespace: dep.Namespace, Name: dep.Name,
			Severity: sev, Reason: "replicas_unavailable",
			Detail:  fmt.Sprintf("%d/%d ready", dep.Status.ReadyReplicas, desired),
			FoundAt: now,
		})
	}

	for _, cond := range dep.Status.Conditions {
		if cond.Type == appsv1.DeploymentProgressing && cond.Status == "False" {
			issues = append(issues, Issue{
				Resource: "deployment", Namespace: dep.Namespace, Name: dep.Name,
				Severity: SeverityCritical, Reason: "rollout_stuck",
				Detail: cond.Message, FoundAt: now,
			})
		}
	}

	return issues
}
