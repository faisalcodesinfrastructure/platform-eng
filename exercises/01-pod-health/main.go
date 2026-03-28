// =============================================================================
// Exercise 1 — Pod Health Reporter
// Location: platform-eng/exercises/01-pod-health/main.go
//
// This program connects to your local Kind cluster using client-go,
// lists all pods across all namespaces, classifies their health status,
// and prints a formatted report.
//
// Run: go run 01-pod-health/main.go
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

	// corev1 contains the Go types for core Kubernetes resources:
	// Pod, Node, Namespace, Service, ConfigMap, Secret, etc.
	corev1 "k8s.io/api/core/v1"

	// metav1 contains the Go types for Kubernetes metadata:
	// ListOptions, ObjectMeta, Time, etc.
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	// clientcmd reads your kubeconfig file (~/.kube/config) and builds
	// the connection configuration for the API server.
	"k8s.io/client-go/tools/clientcmd"

	// kubernetes gives you the typed clientset — one client per
	// Kubernetes API group (CoreV1, AppsV1, BatchV1, etc.)
	"k8s.io/client-go/kubernetes"
)

// podReport holds the classified health data for a single pod.
// We build a slice of these and print them at the end.
type podReport struct {
	namespace string
	name      string
	phase     string // Running, Pending, Failed, Succeeded, Unknown
	restarts  int32  // total restarts across all containers
	message   string // extra detail for non-Running pods
	healthy   bool
	containers []containerReport
}


// containerReport holds health data for a single container within a pod.
// A pod can have multiple containers — each gets its own containerReport.
type containerReport struct {
	name     string // container name e.g. "manager", "coredns"
	status   string // "Running", "Waiting", "Terminated"
	reason   string // if Waiting: "CrashLoopBackOff", "ErrImagePull" etc.
	restarts int32  // restart count for this specific container
	ready    bool   // is this container ready to serve traffic
}

func main() {
	// -------------------------------------------------------------------------
	// Step 1 — locate the kubeconfig file
	// -------------------------------------------------------------------------
	// Kind writes your cluster credentials to ~/.kube/config when you run
	// "kind create cluster". We find the home directory first, then build
	// the full path to the kubeconfig file.
	//
	// os.UserHomeDir() works on Mac, Linux, and Windows — no hardcoding.


	// Parse command line flags
	// flag.String defines a string flag with a name, default value, and description
	// The default "" means all namespaces when passed to the Pods() call
	

	namespace := flag.String("namespace", "", "filter pods by namespace — empty means all namespaces")
	flag.Parse()

	homeDir, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error finding home directory: %v\n", err)
		os.Exit(1)
	}

	// filepath.Join builds the path correctly for the OS.
	// On Mac this produces: /Users/you/.kube/config
	kubeconfigPath := filepath.Join(homeDir, ".kube", "config")

	// -------------------------------------------------------------------------
	// Step 2 — build the REST config from kubeconfig
	// -------------------------------------------------------------------------
	// clientcmd.BuildConfigFromFlags reads the kubeconfig file and returns
	// a *rest.Config containing:
	//   - The API server URL (e.g. https://127.0.0.1:PORT)
	//   - TLS certificates for secure communication
	//   - Authentication token or client certificate
	//
	// The first argument is the master URL — we pass "" to use whatever
	// is set as the current context in the kubeconfig (kind-platform-local).
	config, err := clientcmd.BuildConfigFromFlags("", kubeconfigPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error building kubeconfig: %v\n", err)
		os.Exit(1)
	}

	// -------------------------------------------------------------------------
	// Step 3 — create the clientset
	// -------------------------------------------------------------------------
	// kubernetes.NewForConfig takes the REST config and returns a Clientset.
	// The Clientset has one typed client per API group:
	//   clientset.CoreV1()   — pods, nodes, services, configmaps, secrets
	//   clientset.AppsV1()   — deployments, daemonsets, statefulsets
	//   clientset.BatchV1()  — jobs, cronjobs
	// This is the main object you use for all API calls.
	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error creating clientset: %v\n", err)
		os.Exit(1)
	}

	// -------------------------------------------------------------------------
	// Step 4 — create a context with timeout
	// -------------------------------------------------------------------------
	// Go contexts control cancellation and timeouts across goroutines.
	// We give the API call 30 seconds to complete. If it takes longer,
	// the context cancels the request automatically.
	// context.WithTimeout returns the context AND a cancel function.
	// Calling cancel() releases resources — always defer it.
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// -------------------------------------------------------------------------
	// Step 5 — list all pods across all namespaces
	// -------------------------------------------------------------------------
	// CoreV1().Pods("") — the empty string means "all namespaces".
	// Pass a specific namespace string to filter: Pods("flux-system")
	//
	// metav1.ListOptions{} — empty options means "get everything".
	// You can add LabelSelector, FieldSelector, Limit etc. here.
	//
	// The return type is *corev1.PodList which has an Items field:
	// []corev1.Pod — a slice of fully typed Pod structs.
	// *namespace dereferences the pointer to get the string value
	// If --namespace was not passed, *namespace is "" which means all namespaces
	// If --namespace flux-system was passed, *namespace is "flux-system"
	
	podList, err := clientset.CoreV1().Pods(*namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		fmt.Fprintf(os.Stderr, "error listing pods: %v\n", err)
		os.Exit(1)
	}

	// -------------------------------------------------------------------------
	// Step 6 — classify each pod
	// -------------------------------------------------------------------------
	// We iterate over the pod list and build our report structs.
	// Pod health has two levels:
	//   pod.Status.Phase — the high-level phase (Running, Pending, Failed...)
	//   pod.Status.ContainerStatuses — per-container detail
	//
	// A pod can show Phase=Running but have a container in CrashLoopBackOff.
	// We check both levels to get a complete picture.
	var reports []podReport

	// Counters for the summary at the bottom
	var countRunning, countPending, countFailed, countUnknown int

	for _, pod := range podList.Items {
		report := classifyPod(pod)
		reports = append(reports, report)

		// Increment the right counter
		switch report.phase {
		case "Running", "Succeeded":
			countRunning++
		case "Pending":
			countPending++
		case "Failed":
			countFailed++
		default:
			countUnknown++
		}
	}

	// -------------------------------------------------------------------------
	// Step 7 — print the report
	// -------------------------------------------------------------------------
	// tabwriter aligns output into columns automatically.
	// The arguments control minimum column width, tab width, and padding.
	fmt.Println("=== Pod Health Report ===")
	fmt.Printf("Timestamp: %s\n\n", time.Now().Format("2006-01-02 15:04:05"))

	// tabwriter.NewWriter(output, minwidth, tabwidth, padding, padchar, flags)
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "NAMESPACE\tNAME\tSTATUS\tRESTARTS\tMESSAGE")
	fmt.Fprintln(w, "---------\t----\t------\t--------\t-------")

	for _, r := range reports {
		name := r.name
		if len(name) > 45 {
			name = name[:42] + "..."
		}
		status := r.phase
		if !r.healthy {
			status = "⚠ " + status
		}
	
		// Print the pod row — same as before
		fmt.Fprintf(w, "%s\t%s\t%s\t%d\t%s\n",
			r.namespace, name, status, r.restarts, r.message)
	
		// Print one sub-row per container underneath the pod row.
		// The namespace column is blank — we use └─ to show it is a child.
		for _, c := range r.containers {
			containerStatus := c.status
			if !c.ready {
				containerStatus = "⚠ " + containerStatus
			}
	
			// Build the reason string — only show if non-empty
			reason := c.reason
			if !c.ready && reason == "" {
				reason = "not ready"
			}
	
			fmt.Fprintf(w, "\t└─ %s\t%s\t%d\t%s\n",
				c.name, containerStatus, c.restarts, reason)
		}
	}
	w.Flush()

	// Print summary
	fmt.Printf("\nSummary\n")
	fmt.Printf("-------\n")
	fmt.Printf("Total pods:  %d\n", len(reports))
	fmt.Printf("Running:     %d\n", countRunning)
	fmt.Printf("Pending:     %d\n", countPending)
	fmt.Printf("Failed:      %d\n", countFailed)
	fmt.Printf("Unknown:     %d\n", countUnknown)

	// Exit with code 1 if any pods are unhealthy
	// This makes the tool usable in CI pipelines and health checks
	if countPending > 0 || countFailed > 0 || countUnknown > 0 {
		os.Exit(1)
	}
}

// classifyPod inspects a Pod and returns a podReport with health classification.
// This is a pure function — it takes a pod and returns a report, no side effects.
func classifyPod(pod corev1.Pod) podReport {
	report := podReport{
		namespace: pod.Namespace,
		name:      pod.Name,
		phase:     string(pod.Status.Phase),
		healthy:   true,
	}

	// Count total restarts across all containers in the pod.
	// A high restart count indicates a crash loop even if the pod
	// currently shows Running.
	var totalRestarts int32
	for _, cs := range pod.Status.ContainerStatuses {
		totalRestarts += cs.RestartCount
	
		// Build a containerReport for this container
		cr := containerReport{
			name:     cs.Name,
			restarts: cs.RestartCount,
			ready:    cs.Ready,
		}
	
		// Determine the container status from its State field.
		// Exactly one of Running, Waiting, or Terminated will be non-nil.
		if cs.State.Running != nil {
			// Container is actively running
			cr.status = "Running"
		} else if cs.State.Waiting != nil {
			// Container is waiting — Reason tells us why
			cr.status = "Waiting"
			cr.reason = cs.State.Waiting.Reason
		} else if cs.State.Terminated != nil {
			// Container finished — could be normal (exit 0) or crashed (exit non-0)
			cr.status = "Terminated"
			if cs.State.Terminated.ExitCode != 0 {
				cr.reason = fmt.Sprintf("exit code %d", cs.State.Terminated.ExitCode)
			}
		} else {
			cr.status = "Unknown"
		}
	
		// Check for bad waiting reasons — same as before
		if cs.State.Waiting != nil {
			reason := cs.State.Waiting.Reason
			if reason == "CrashLoopBackOff" ||
				reason == "ErrImagePull" ||
				reason == "ImagePullBackOff" ||
				reason == "OOMKilled" {
				report.healthy = false
				report.message = reason
			}
		}
	
		// Add this container's report to the pod report
		report.containers = append(report.containers, cr)
	}
	// report.restarts = totalRestarts

	// Flag high restart counts — pod may be in a crash loop
	// even if it is currently Running
	if totalRestarts > 5 {
		report.healthy = false
		if report.message == "" {
			report.message = fmt.Sprintf("high restart count: %d", totalRestarts)
		}
	}

	// Override healthy flag based on phase
	switch pod.Status.Phase {
	case corev1.PodRunning, corev1.PodSucceeded:
		// healthy unless a container check above flagged it
	case corev1.PodPending:
		report.healthy = false
		if report.message == "" {
			report.message = "pod is pending"
		}
	case corev1.PodFailed:
		report.healthy = false
		if report.message == "" {
			report.message = pod.Status.Message
		}
	default:
		report.healthy = false
		report.message = "unknown phase"
	}

	return report
}
