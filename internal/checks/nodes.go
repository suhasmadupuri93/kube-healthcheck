package checks

import (
	"context"
	"fmt"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

// NodeCheck flags nodes that are NotReady or under memory/disk/pid pressure.
type NodeCheck struct {
	Client kubernetes.Interface
}

func NewNodeCheck(c kubernetes.Interface) *NodeCheck {
	return &NodeCheck{Client: c}
}

func (n *NodeCheck) Name() string { return "nodes" }

func (n *NodeCheck) Run(ctx context.Context) ([]Issue, error) {
	nodes, err := n.Client.CoreV1().Nodes().List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("listing nodes: %w", err)
	}

	now := time.Now()
	var issues []Issue
	for _, node := range nodes.Items {
		issues = append(issues, evaluateNode(node, now)...)
	}
	return issues, nil
}

func evaluateNode(node corev1.Node, now time.Time) []Issue {
	var issues []Issue

	for _, cond := range node.Status.Conditions {
		switch cond.Type {
		case corev1.NodeReady:
			if cond.Status != corev1.ConditionTrue {
				issues = append(issues, Issue{
					Resource: "node", Name: node.Name,
					Severity: SeverityCritical, Reason: "node_not_ready",
					Detail: cond.Message, FoundAt: now,
				})
			}
		case corev1.NodeMemoryPressure, corev1.NodeDiskPressure, corev1.NodePIDPressure:
			if cond.Status == corev1.ConditionTrue {
				issues = append(issues, Issue{
					Resource: "node", Name: node.Name,
					Severity: SeverityWarning,
					Reason:   fmt.Sprintf("node_%s", cond.Type),
					Detail:   cond.Message, FoundAt: now,
				})
			}
		}
	}

	return issues
}
