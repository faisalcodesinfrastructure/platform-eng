// =============================================================================
// Exercise 3 — Flux GitOps Drift Detector
// Location: platform-eng/exercises/03-flux-drift/main.go
//
// Queries the cluster for all Flux Kustomization and HelmRelease resources
// and reports their sync status. Supports watch mode and force reconcile.
//
// Run: go run 03-flux-drift/main.go
// Run: go run 03-flux-drift/main.go --stale-after 10m
// Run: go run 03-flux-drift/main.go --namespace flux-system
// Run: go run 03-flux-drift/main.go --watch
// Run: go run 03-flux-drift/main.go --reconcile flux-system/flux-system
// =============================================================================

package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/tabwriter"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/tools/clientcmd"
)

// fluxResource holds the parsed status of a single Flux-managed resource.
type fluxResource struct {
	namespace   string
	name        string
	kind        string
	ready       bool
	suspended   bool
	reason      string
	message     string
	lastApplied time.Time
	stale       bool
}

// GVR identifiers for Flux CRDs.
// Group:    the API group the CRD belongs to
// Version:  the API version
// Resource: plural lowercase resource name
var kustomizationGVR = schema.GroupVersionResource{
	Group:    "kustomize.toolkit.fluxcd.io",
	Version:  "v1",
	Resource: "kustomizations",
}

var helmReleaseGVR = schema.GroupVersionResource{
	Group:    "helm.toolkit.fluxcd.io",
	Version:  "v2",
	Resource: "helmreleases",
}

func main() {
	// -------------------------------------------------------------------------
	// Flags
	// -------------------------------------------------------------------------
	namespace := flag.String("namespace", "",
		"filter by namespace — empty means all namespaces")
	staleAfter := flag.Duration("stale-after", 5*time.Minute,
		"flag resources not reconciled within this duration (e.g. 10m, 1h)")
	watch := flag.Bool("watch", false,
		"re-run every 30 seconds — press Ctrl+C to stop")
	reconcile := flag.String("reconcile", "",
		"force reconcile a resource — format: namespace/name (e.g. flux-system/flux-system)")
	flag.Parse()

	// -------------------------------------------------------------------------
	// Build kubeconfig and dynamic client
	// -------------------------------------------------------------------------
	homeDir, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error finding home directory: %v\n", err)
		os.Exit(1)
	}

	config, err := clientcmd.BuildConfigFromFlags("",
		filepath.Join(homeDir, ".kube", "config"))
	if err != nil {
		fmt.Fprintf(os.Stderr, "error building kubeconfig: %v\n", err)
		os.Exit(1)
	}

	// dynamic.NewForConfig creates a client that works with any resource type
	// including Custom Resources like Flux Kustomization and HelmRelease.
	// Unlike the typed clientset, it returns unstructured objects.
	dynamicClient, err := dynamic.NewForConfig(config)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error creating dynamic client: %v\n", err)
		os.Exit(1)
	}

	// -------------------------------------------------------------------------
	// Challenge 3 — force reconcile a named resource
	// -------------------------------------------------------------------------
	// Flux watches for the annotation reconcile.fluxcd.io/requestedAt.
	// When this annotation is set to the current time, Flux triggers an
	// immediate reconciliation without waiting for the next sync interval.
	// This is exactly what 'flux reconcile' does under the hood.
	if *reconcile != "" {
		parts := strings.SplitN(*reconcile, "/", 2)
		if len(parts) != 2 {
			fmt.Fprintf(os.Stderr, "error: --reconcile format must be namespace/name\n")
			fmt.Fprintf(os.Stderr, "example: --reconcile flux-system/flux-system\n")
			os.Exit(1)
		}
		ns, name := parts[0], parts[1]

		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()

		if err := forceReconcile(ctx, dynamicClient, ns, name); err != nil {
			fmt.Fprintf(os.Stderr, "error forcing reconcile: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("✓ Reconciliation triggered for Kustomization %s/%s\n", ns, name)
		fmt.Printf("  Watch progress: flux get kustomizations -n %s\n", ns)
		return
	}

	// -------------------------------------------------------------------------
	// Main loop — run once or watch mode
	// -------------------------------------------------------------------------
	// In watch mode we loop forever, re-querying the cluster and
	// refreshing the display every 30 seconds.
	// In normal mode we run once and exit.
	for {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)

		// Query all Flux resources
		allResources, queryErr := queryAllResources(dynamicClient, ctx, *namespace, *staleAfter)
		cancel()

		if queryErr != nil {
			fmt.Fprintf(os.Stderr, "error querying cluster: %v\n", queryErr)
			if !*watch {
				os.Exit(1)
			}
		}

		// Clear screen in watch mode — ANSI escape codes
		// \033[2J clears the screen
		// \033[H  moves cursor to top-left
		if *watch {
			fmt.Print("\033[2J\033[H")
		}

		// Print the report
		healthy := printReport(allResources, *staleAfter)

		// In normal mode: exit with appropriate code
		if !*watch {
			if !healthy {
				os.Exit(1)
			}
			return
		}

		// In watch mode: wait 30 seconds then loop again
		fmt.Printf("\nRefreshing in 30s — press Ctrl+C to stop\n")
		time.Sleep(30 * time.Second)
	}
}

// queryAllResources fetches all Flux Kustomization and HelmRelease resources.
// Returns a combined slice of fluxResource structs ready for reporting.
func queryAllResources(
	client dynamic.Interface,
	ctx context.Context,
	namespace string,
	staleAfter time.Duration,
) ([]fluxResource, error) {

	var all []fluxResource

	// Query Kustomizations
	kustomizations, err := queryGVR(client, ctx, kustomizationGVR, namespace, "Kustomization", staleAfter)
	if err != nil {
		return nil, fmt.Errorf("listing Kustomizations: %w", err)
	}
	all = append(all, kustomizations...)

	// Query HelmReleases — not a fatal error if none exist yet
	helmReleases, err := queryGVR(client, ctx, helmReleaseGVR, namespace, "HelmRelease", staleAfter)
	if err != nil {
		// HelmRelease CRD may not exist if no apps are deployed yet
		fmt.Fprintf(os.Stderr, "note: no HelmRelease resources found (deploy an app in Phase 3)\n")
	} else {
		all = append(all, helmReleases...)
	}

	return all, nil
}

// queryGVR lists all resources of a given GroupVersionResource
// and parses them into fluxResource structs.
func queryGVR(
	client dynamic.Interface,
	ctx context.Context,
	gvr schema.GroupVersionResource,
	namespace string,
	kind string,
	staleAfter time.Duration,
) ([]fluxResource, error) {

	// The dynamic client API:
	//   client.Resource(GVR)          — specify resource type
	//   .Namespace("")                — "" means all namespaces
	//   .List(ctx, ListOptions{})     — fetch the list
	list, err := client.Resource(gvr).
		Namespace(namespace).
		List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	var resources []fluxResource
	for _, item := range list.Items {
		resources = append(resources,
			parseFluxResource(item.Object, kind, staleAfter))
	}
	return resources, nil
}

// printReport prints the formatted report and returns true if all healthy.
func printReport(resources []fluxResource, staleAfter time.Duration) bool {
	fmt.Println("=== Flux GitOps Drift Detector ===")
	fmt.Printf("Timestamp:   %s\n", time.Now().Format("2006-01-02 15:04:05"))
	fmt.Printf("Stale after: %s\n\n", staleAfter.String())

	if len(resources) == 0 {
		fmt.Println("No Flux resources found.")
		fmt.Println("Is Flux bootstrapped? Run: flux get all")
		return true
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "KIND\tNAMESPACE\tNAME\tREADY\tSUSPENDED\tLAST APPLIED\tSTATUS")
	fmt.Fprintln(w, "----\t---------\t----\t-----\t---------\t------------\t------")

	var countReady, countNotReady, countSuspended, countStale int

	for _, r := range resources {
		readyStr := "✓ True"
		if !r.ready {
			readyStr = "✗ False"
			countNotReady++
		} else {
			countReady++
		}

		suspendedStr := "No"
		if r.suspended {
			suspendedStr = "Yes"
			countSuspended++
		}

		lastAppliedStr := "never"
		if !r.lastApplied.IsZero() {
			ago := time.Since(r.lastApplied)
			lastAppliedStr = formatDuration(ago) + " ago"
		}

		if r.stale {
			lastAppliedStr = "⚠ " + lastAppliedStr
			countStale++
		}

		status := r.reason
		if r.message != "" && len(r.message) < 60 {
			status = r.message
		}

		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\t%s\n",
			r.kind, r.namespace, r.name,
			readyStr, suspendedStr, lastAppliedStr, status)
	}
	w.Flush()

	fmt.Printf("\nSummary\n")
	fmt.Printf("-------\n")
	fmt.Printf("Total:       %d\n", len(resources))
	fmt.Printf("Ready:       %d\n", countReady)
	fmt.Printf("Not ready:   %d\n", countNotReady)
	fmt.Printf("Suspended:   %d\n", countSuspended)
	fmt.Printf("Stale:       %d\n", countStale)

	healthy := countNotReady == 0 && countStale == 0
	if !healthy {
		fmt.Println("\n⚠  Drift detected — run with --reconcile flux-system/flux-system to force sync")
	} else {
		fmt.Println("\n✓  All resources synced and healthy")
	}

	return healthy
}

// forceReconcile triggers an immediate Flux reconciliation by annotating
// the Kustomization resource with the current timestamp.
//
// This is exactly what 'flux reconcile kustomization <name>' does —
// it patches the resource with reconcile.fluxcd.io/requestedAt annotation.
// Flux watches for this annotation and triggers a sync immediately.
func forceReconcile(
	ctx context.Context,
	client dynamic.Interface,
	namespace string,
	name string,
) error {
	// RFC3339Nano is the timestamp format Flux expects
	now := time.Now().UTC().Format(time.RFC3339Nano)

	// JSON merge patch — the simplest patch format.
	// We are adding/updating one annotation on the resource's metadata.
	// types.MergePatchType tells the API server which patch format we're using.
	patch := fmt.Sprintf(
		`{"metadata":{"annotations":{"reconcile.fluxcd.io/requestedAt":%q}}}`,
		now,
	)

	_, err := client.Resource(kustomizationGVR).
		Namespace(namespace).
		Patch(ctx, name, types.MergePatchType, []byte(patch), metav1.PatchOptions{})

	return err
}

// parseFluxResource extracts health information from an unstructured Flux object.
// The object is a map[string]interface{} — the raw JSON from the Kubernetes API.
func parseFluxResource(
	obj map[string]interface{},
	kind string,
	staleAfter time.Duration,
) fluxResource {
	r := fluxResource{kind: kind}

	// metadata — standard across all Kubernetes resources
	if metadata, ok := obj["metadata"].(map[string]interface{}); ok {
		r.namespace, _ = metadata["namespace"].(string)
		r.name, _ = metadata["name"].(string)
	}

	// spec.suspend — true means Flux will not reconcile this resource
	if spec, ok := obj["spec"].(map[string]interface{}); ok {
		r.suspended, _ = spec["suspend"].(bool)
	}

	// status.conditions — array of condition objects
	// We look for type=Ready to determine overall health
	if status, ok := obj["status"].(map[string]interface{}); ok {
		if conditions, ok := status["conditions"].([]interface{}); ok {
			for _, c := range conditions {
				condition, ok := c.(map[string]interface{})
				if !ok {
					continue
				}
				condType, _ := condition["type"].(string)
				if condType != "Ready" {
					continue
				}
				condStatus, _ := condition["status"].(string)
				r.ready = condStatus == "True"
				r.reason, _ = condition["reason"].(string)
				r.message, _ = condition["message"].(string)

				// lastTransitionTime — when this condition last changed
				if ltt, ok := condition["lastTransitionTime"].(string); ok {
					if t, err := time.Parse(time.RFC3339, ltt); err == nil {
						r.lastApplied = t
					}
				}
			}
		}

		// lastHandledReconcileAt is more accurate — prefer it if present
		if lh, ok := status["lastHandledReconcileAt"].(string); ok && lh != "" {
			if t, err := time.Parse(time.RFC3339, lh); err == nil {
				r.lastApplied = t
			}
		}
	}

	if !r.lastApplied.IsZero() {
		r.stale = time.Since(r.lastApplied) > staleAfter
	}

	return r
}

// formatDuration produces a human-readable duration string.
func formatDuration(d time.Duration) string {
	d = d.Round(time.Second)
	if d < time.Minute {
		return fmt.Sprintf("%ds", int(d.Seconds()))
	}
	if d < time.Hour {
		return fmt.Sprintf("%dm%ds", int(d.Minutes()), int(d.Seconds())%60)
	}
	return fmt.Sprintf("%dh%dm", int(d.Hours()), int(d.Minutes())%60)
}
