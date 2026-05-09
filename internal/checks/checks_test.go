package checks

import (
	"context"
	"testing"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"
)

func TestPodCheckFlagsCrashLoop(t *testing.T) {
	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: "broken", Namespace: "default"},
		Status: corev1.PodStatus{
			Phase: corev1.PodRunning,
			ContainerStatuses: []corev1.ContainerStatus{
				{
					Name:         "app",
					RestartCount: 8,
					State: corev1.ContainerState{
						Waiting: &corev1.ContainerStateWaiting{Reason: "CrashLoopBackOff"},
					},
				},
			},
		},
	}
	client := fake.NewSimpleClientset(pod)
	check := NewPodCheck(client, "")

	issues, err := check.Run(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var sawCrashLoop, sawRestart bool
	for _, iss := range issues {
		if iss.Reason == "crash_loop_backoff" {
			sawCrashLoop = true
		}
		if iss.Reason == "high_restart_count" {
			sawRestart = true
		}
	}
	if !sawCrashLoop {
		t.Error("expected crash_loop_backoff issue")
	}
	if !sawRestart {
		t.Error("expected high_restart_count issue")
	}
}

func TestNodeCheckFlagsNotReady(t *testing.T) {
	node := &corev1.Node{
		ObjectMeta: metav1.ObjectMeta{Name: "node-1"},
		Status: corev1.NodeStatus{
			Conditions: []corev1.NodeCondition{
				{Type: corev1.NodeReady, Status: corev1.ConditionFalse, Message: "kubelet stopped"},
				{Type: corev1.NodeMemoryPressure, Status: corev1.ConditionTrue, Message: "low memory"},
			},
		},
	}
	client := fake.NewSimpleClientset(node)
	check := NewNodeCheck(client)

	issues, err := check.Run(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(issues) != 2 {
		t.Fatalf("expected 2 issues, got %d", len(issues))
	}
}

func TestDeploymentCheckFlagsReplicaShortfall(t *testing.T) {
	desired := int32(3)
	dep := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{Name: "api", Namespace: "default"},
		Spec:       appsv1.DeploymentSpec{Replicas: &desired},
		Status:     appsv1.DeploymentStatus{ReadyReplicas: 1},
	}
	client := fake.NewSimpleClientset(dep)
	check := NewDeploymentCheck(client, "")

	issues, err := check.Run(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(issues) == 0 {
		t.Fatal("expected at least one issue for replica shortfall")
	}
	if issues[0].Severity != SeverityWarning {
		t.Errorf("expected warning (some replicas ready), got %s", issues[0].Severity)
	}
}

func TestRunAggregatesIssues(t *testing.T) {
	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: "stuck", Namespace: "default"},
		Status: corev1.PodStatus{
			Phase: corev1.PodPending,
		},
	}
	pod.CreationTimestamp = metav1.Time{Time: time.Now().Add(-10 * time.Minute)}
	client := fake.NewSimpleClientset(pod)

	checks := []Check{NewPodCheck(client, "")}
	report := Run(context.Background(), checks)

	if report.TotalIssues == 0 {
		t.Error("expected at least one issue")
	}
	if report.ByCheck["pods"] == 0 {
		t.Error("expected pods entry in by_check map")
	}
}
