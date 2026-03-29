// =============================================================================
// Exercise 5 — Cluster Health Snapshot
// Location: platform-eng/exercises/05-cluster-snapshot/main.go
//
// Combines pod health (Ex 1) and node metrics (Ex 4) into a single
// structured JSON report. Demonstrates composable tooling.
//
// Run: go run 05-cluster-snapshot/main.go
// Run: go run 05-cluster-snapshot/main.go --output snapshot.json
// =============================================================================

package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
	versioned "k8s.io/metrics/pkg/client/clientset/versioned"
)

// snapshot is the top-level report structure
type snapshot struct {
	Timestamp   string        `json:"timestamp"`
	Cluster     string        `json:"cluster"`
	Nodes       []nodeSnap    `json:"nodes"`
	Pods        []podSnap     `json:"pods"`
	Summary     snapSummary   `json:"summary"`
}

type nodeSnap struct {
	Name       string  `json:"name"`
	Role       string  `json:"role"`
	Status     string  `json:"status"`
	CPUPercent float64 `json:"cpu_percent"`
	MemPercent float64 `json:"mem_percent"`
	Alert      bool    `json:"alert"`
}

type podSnap struct {
	Namespace string `json:"namespace"`
	Name      string `json:"name"`
	Phase     string `json:"phase"`
	Restarts  int32  `json:"restarts"`
	Healthy   bool   `json:"healthy"`
	Message   string `json:"message,omitempty"`
}

type snapSummary struct {
	TotalNodes    int `json:"total_nodes"`
	AlertNodes    int `json:"alert_nodes"`
	TotalPods     int `json:"total_pods"`
	UnhealthyPods int `json:"unhealthy_pods"`
	HealthScore   int `json:"health_score"` // 0-100
}

func main() {
	output := flag.String("output", "", "write JSON to this file instead of stdout")
	cpuThreshold := flag.Float64("cpu-threshold", 70, "CPU alert threshold percent")
	memThreshold := flag.Float64("mem-threshold", 80, "memory alert threshold percent")
	flag.Parse()

	homeDir, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	kubeconfigPath := filepath.Join(homeDir, ".kube", "config")

	config, err := clientcmd.BuildConfigFromFlags("", kubeconfigPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error building kubeconfig: %v\n", err)
		os.Exit(1)
	}

	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error creating clientset: %v\n", err)
		os.Exit(1)
	}

	metricsClient, err := versioned.NewForConfig(config)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error creating metrics client: %v\n", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	snap := snapshot{
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Cluster:   "platform-local",
	}

	// ── Nodes ────────────────────────────────────────────────────────────────
	nodeList, err := clientset.CoreV1().Nodes().List(ctx, metav1.ListOptions{})
	if err != nil {
		fmt.Fprintf(os.Stderr, "error listing nodes: %v\n", err)
		os.Exit(1)
	}

	metricsList, _ := metricsClient.MetricsV1beta1().NodeMetricses().List(ctx, metav1.ListOptions{})
	metricsMap := make(map[string]corev1.ResourceList)
	if metricsList != nil {
		for _, m := range metricsList.Items {
			metricsMap[m.Name] = m.Usage
		}
	}

	for _, node := range nodeList.Items {
		ns := nodeSnap{Name: node.Name, Status: "Ready"}

		labels := node.Labels
		if _, ok := labels["node-role.kubernetes.io/control-plane"]; ok {
			ns.Role = "control-plane"
		} else if role, ok := labels["node-role"]; ok {
			ns.Role = role
		} else {
			ns.Role = "worker"
		}

		for _, c := range node.Status.Conditions {
			if c.Type == corev1.NodeReady && c.Status != corev1.ConditionTrue {
				ns.Status = "NotReady"
			}
		}

		if usage, ok := metricsMap[node.Name]; ok {
			cpuTotal := node.Status.Allocatable.Cpu().MilliValue()
			memTotal := node.Status.Allocatable.Memory().Value()
			if cpuTotal > 0 {
				ns.CPUPercent = float64(usage.Cpu().MilliValue()) / float64(cpuTotal) * 100
			}
			if memTotal > 0 {
				ns.MemPercent = float64(usage.Memory().Value()) / float64(memTotal) * 100
			}
		}

		ns.Alert = ns.CPUPercent > *cpuThreshold || ns.MemPercent > *memThreshold
		snap.Nodes = append(snap.Nodes, ns)
	}

	// ── Pods ─────────────────────────────────────────────────────────────────
	podList, err := clientset.CoreV1().Pods("").List(ctx, metav1.ListOptions{})
	if err != nil {
		fmt.Fprintf(os.Stderr, "error listing pods: %v\n", err)
		os.Exit(1)
	}

	for _, pod := range podList.Items {
		ps := podSnap{
			Namespace: pod.Namespace,
			Name:      pod.Name,
			Phase:     string(pod.Status.Phase),
			Healthy:   pod.Status.Phase == corev1.PodRunning || pod.Status.Phase == corev1.PodSucceeded,
		}
		for _, cs := range pod.Status.ContainerStatuses {
			ps.Restarts += cs.RestartCount
			if cs.State.Waiting != nil {
				reason := cs.State.Waiting.Reason
				if reason == "CrashLoopBackOff" || reason == "ErrImagePull" || reason == "ImagePullBackOff" {
					ps.Healthy = false
					ps.Message = reason
				}
			}
		}
		snap.Pods = append(snap.Pods, ps)
	}

	// ── Summary ───────────────────────────────────────────────────────────────
	var alertNodes, unhealthyPods int
	for _, n := range snap.Nodes {
		if n.Alert {
			alertNodes++
		}
	}
	for _, p := range snap.Pods {
		if !p.Healthy {
			unhealthyPods++
		}
	}

	snap.Summary = snapSummary{
		TotalNodes:    len(snap.Nodes),
		AlertNodes:    alertNodes,
		TotalPods:     len(snap.Pods),
		UnhealthyPods: unhealthyPods,
	}

	// Health score: start at 100, deduct for alerts and unhealthy pods
	score := 100
	if len(snap.Nodes) > 0 {
		score -= (alertNodes * 100 / len(snap.Nodes)) / 2
	}
	if len(snap.Pods) > 0 {
		score -= (unhealthyPods * 100 / len(snap.Pods)) / 2
	}
	if score < 0 {
		score = 0
	}
	snap.Summary.HealthScore = score

	// ── Output ────────────────────────────────────────────────────────────────
	data, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "error marshalling JSON: %v\n", err)
		os.Exit(1)
	}

	if *output != "" {
		if err := os.WriteFile(*output, data, 0644); err != nil {
			fmt.Fprintf(os.Stderr, "error writing file: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("✓ Snapshot written to %s\n", *output)
		fmt.Printf("  Health score: %d/100\n", score)
		fmt.Printf("  Nodes: %d total, %d alerts\n", len(snap.Nodes), alertNodes)
		fmt.Printf("  Pods:  %d total, %d unhealthy\n", len(snap.Pods), unhealthyPods)
	} else {
		fmt.Println(string(data))
	}

	if alertNodes > 0 || unhealthyPods > 0 {
		os.Exit(1)
	}
}
