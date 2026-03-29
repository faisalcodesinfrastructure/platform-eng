// =============================================================================
// Exercise 4 — Node Resource Analyser
// Location: platform-eng/exercises/04-node-analyser/main.go
//
// Reads real-time CPU and memory usage per node via the Metrics API,
// compares against configurable thresholds, and flags hot nodes.
//
// Run: go run 04-node-analyser/main.go
// Run: go run 04-node-analyser/main.go --cpu-threshold 50 --mem-threshold 70
// =============================================================================

package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"text/tabwriter"
	"time"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"

	// metrics client — typed client for the Kubernetes Metrics API
	// This is what kubectl top nodes uses under the hood
	versioned "k8s.io/metrics/pkg/client/clientset/versioned"
)

// nodeReport holds resource usage data for a single node
type nodeReport struct {
	name        string
	role        string  // control-plane, shared-services, app
	cpuUsed     int64   // millicores
	cpuTotal    int64   // millicores
	cpuPercent  float64
	memUsed     int64   // bytes
	memTotal    int64   // bytes
	memPercent  float64
	cpuAlert    bool
	memAlert    bool
}

func main() {
	cpuThreshold := flag.Float64("cpu-threshold", 70,
		"CPU usage percentage that triggers an alert")
	memThreshold := flag.Float64("mem-threshold", 80,
		"memory usage percentage that triggers an alert")
	flag.Parse()

	// Build config and clients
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

	// Typed clientset — for listing nodes and their allocatable capacity
	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error creating clientset: %v\n", err)
		os.Exit(1)
	}

	// Metrics clientset — for reading live CPU and memory usage
	// Requires metrics-server to be installed in the cluster
	metricsClient, err := versioned.NewForConfig(config)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error creating metrics client: %v\n", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Fetch node capacity (allocatable resources)
	// Allocatable = node capacity minus system reserved resources
	nodeList, err := clientset.CoreV1().Nodes().List(ctx, metav1.ListOptions{})
	if err != nil {
		fmt.Fprintf(os.Stderr, "error listing nodes: %v\n", err)
		os.Exit(1)
	}

	// Fetch live metrics
	// NodeMetricses returns CPU and memory usage for each node
	metricsList, err := metricsClient.MetricsV1beta1().NodeMetricses().List(ctx, metav1.ListOptions{})
	if err != nil {
		fmt.Fprintf(os.Stderr, "error fetching metrics: %v\n", err)
		fmt.Fprintf(os.Stderr, "Is metrics-server installed? Run:\n")
		fmt.Fprintf(os.Stderr, "  kubectl apply -f https://github.com/kubernetes-sigs/metrics-server/releases/latest/download/components.yaml\n")
		os.Exit(1)
	}

	// Build a map of node name → metrics for easy lookup
	metricsMap := make(map[string]corev1.ResourceList)
	for _, m := range metricsList.Items {
		metricsMap[m.Name] = m.Usage
	}

	// Build reports
	var reports []nodeReport
	for _, node := range nodeList.Items {
		report := buildNodeReport(node, metricsMap, *cpuThreshold, *memThreshold)
		reports = append(reports, report)
	}

	// Print report
	fmt.Println("=== Node Resource Analyser ===")
	fmt.Printf("Timestamp:     %s\n", time.Now().Format("2006-01-02 15:04:05"))
	fmt.Printf("CPU threshold: %.0f%%\n", *cpuThreshold)
	fmt.Printf("Mem threshold: %.0f%%\n\n", *memThreshold)

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "NODE\tROLE\tCPU USED\tCPU TOTAL\tCPU%\tMEM USED\tMEM TOTAL\tMEM%\tSTATUS")
	fmt.Fprintln(w, "----\t----\t--------\t---------\t----\t--------\t---------\t----\t------")

	var alertCount int
	for _, r := range reports {
		cpuStr := fmt.Sprintf("%dm", r.cpuUsed)
		cpuTotalStr := fmt.Sprintf("%dm", r.cpuTotal)
		cpuPctStr := fmt.Sprintf("%.1f%%", r.cpuPercent)
		memStr := formatBytes(r.memUsed)
		memTotalStr := formatBytes(r.memTotal)
		memPctStr := fmt.Sprintf("%.1f%%", r.memPercent)

		status := "✓ OK"
		if r.cpuAlert || r.memAlert {
			status = "⚠ HIGH"
			alertCount++
			if r.cpuAlert {
				cpuPctStr = "⚠ " + cpuPctStr
			}
			if r.memAlert {
				memPctStr = "⚠ " + memPctStr
			}
		}

		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n",
			r.name, r.role,
			cpuStr, cpuTotalStr, cpuPctStr,
			memStr, memTotalStr, memPctStr,
			status)
	}
	w.Flush()

	fmt.Printf("\nSummary\n")
	fmt.Printf("-------\n")
	fmt.Printf("Total nodes:  %d\n", len(reports))
	fmt.Printf("Alerts:       %d\n", alertCount)

	if alertCount > 0 {
		fmt.Println("\n⚠  One or more nodes above threshold")
		os.Exit(1)
	}
	fmt.Println("\n✓  All nodes within acceptable resource usage")
}

// buildNodeReport combines node capacity with live metrics
func buildNodeReport(
	node corev1.Node,
	metricsMap map[string]corev1.ResourceList,
	cpuThreshold float64,
	memThreshold float64,
) nodeReport {
	r := nodeReport{name: node.Name}

	// Determine role from labels
	labels := node.Labels
	if _, ok := labels["node-role.kubernetes.io/control-plane"]; ok {
		r.role = "control-plane"
	} else if role, ok := labels["node-role"]; ok {
		r.role = role
	} else {
		r.role = "worker"
	}

	// Get allocatable capacity
	// resource.Quantity is Kubernetes' type for resource amounts
	// .MilliValue() converts CPU to millicores (1 core = 1000m)
	// .Value() returns bytes for memory
	if cpu, ok := node.Status.Allocatable[corev1.ResourceCPU]; ok {
		r.cpuTotal = cpu.MilliValue()
	}
	if mem, ok := node.Status.Allocatable[corev1.ResourceMemory]; ok {
		r.memTotal = mem.Value()
	}

	// Get live usage from metrics
	if usage, ok := metricsMap[node.Name]; ok {
		if cpu, ok := usage[corev1.ResourceCPU]; ok {
			r.cpuUsed = cpu.MilliValue()
		}
		if mem, ok := usage[corev1.ResourceMemory]; ok {
			r.memUsed = mem.Value()
		}
	}

	// Calculate percentages
	if r.cpuTotal > 0 {
		r.cpuPercent = float64(r.cpuUsed) / float64(r.cpuTotal) * 100
	}
	if r.memTotal > 0 {
		r.memPercent = float64(r.memUsed) / float64(r.memTotal) * 100
	}

	// Check thresholds
	r.cpuAlert = r.cpuPercent > cpuThreshold
	r.memAlert = r.memPercent > memThreshold

	// Prevent unused import error
	_ = resource.MustParse("0")

	return r
}

// formatBytes converts bytes to a human-readable string
func formatBytes(b int64) string {
	const (
		KB = 1024
		MB = 1024 * KB
		GB = 1024 * MB
	)
	switch {
	case b >= GB:
		return fmt.Sprintf("%.1fGi", float64(b)/float64(GB))
	case b >= MB:
		return fmt.Sprintf("%.0fMi", float64(b)/float64(MB))
	case b >= KB:
		return fmt.Sprintf("%.0fKi", float64(b)/float64(KB))
	default:
		return fmt.Sprintf("%dB", b)
	}
}
