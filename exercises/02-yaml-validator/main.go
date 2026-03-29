// =============================================================================
// Exercise 2 — YAML Manifest Validator
// Location: platform-eng/exercises/02-yaml-validator/main.go
//
// Walks a directory tree looking for Kubernetes YAML manifests and
// checks each one for common misconfigurations.
//
// Run: go run 02-yaml-validator/main.go --path /path/to/manifests
// Run: go run 02-yaml-validator/main.go --path /path/to/manifests --format json
// =============================================================================

package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"sigs.k8s.io/yaml"
)

const (
	INFO    = "INFO"
	WARNING = "WARNING"
	ERROR   = "ERROR"
)

type finding struct {
	file     string
	resource string
	severity string
	check    string
	message  string
}

var deprecatedAPIs = map[string]string{
	"apps/v1beta1":                      "apps/v1",
	"apps/v1beta2":                      "apps/v1",
	"extensions/v1beta1":                "apps/v1 or networking.k8s.io/v1",
	"networking.k8s.io/v1beta1":         "networking.k8s.io/v1",
	"rbac.authorization.k8s.io/v1beta1": "rbac.authorization.k8s.io/v1",
}

func main() {
	path := flag.String("path", ".", "path to directory containing YAML manifests")
	format := flag.String("format", "text", "output format: text or json")
	flag.Parse()

	if *format != "json" {	
		fmt.Printf("=== YAML Manifest Validator ===\n")
		fmt.Printf("Scanning: %s\n\n", *path)
	}
	var allFindings []finding
	fileCount := 0

	err := filepath.Walk(*path, func(filePath string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			if strings.HasPrefix(info.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}
		ext := strings.ToLower(filepath.Ext(filePath))
		if ext != ".yaml" && ext != ".yml" {
			return nil
		}
		fileCount++
		findings, err := validateFile(filePath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error reading %s: %v\n", filePath, err)
			return nil
		}
		allFindings = append(allFindings, findings...)
		return nil
	})

	if err != nil {
		fmt.Fprintf(os.Stderr, "error walking path: %v\n", err)
		os.Exit(1)
	}

	// Count by severity
	var errCount, warnCount, infoCount int
	for _, f := range allFindings {
		switch f.severity {
		case ERROR:
			errCount++
		case WARNING:
			warnCount++
		case INFO:
			infoCount++
		}
	}

	// JSON output path
	if *format == "json" {
		printJSON(allFindings)
		if errCount > 0 {
			os.Exit(1)
		}
		return
	}

	// Text output path
	fmt.Printf("Files scanned: %d\n", fileCount)
	fmt.Printf("Findings:      %d\n\n", len(allFindings))

	if len(allFindings) == 0 {
		fmt.Println("No issues found.")
		return
	}

	printFindingsBySeverity(allFindings, ERROR)
	printFindingsBySeverity(allFindings, WARNING)
	printFindingsBySeverity(allFindings, INFO)

	fmt.Printf("\nSummary\n")
	fmt.Printf("-------\n")
	fmt.Printf("ERROR:   %d\n", errCount)
	fmt.Printf("WARNING: %d\n", warnCount)
	fmt.Printf("INFO:    %d\n", infoCount)

	if errCount > 0 {
		os.Exit(1)
	}
}

// validateFile reads and validates a single YAML file.
func validateFile(filePath string) ([]finding, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	documents := splitYAMLDocuments(string(data))
	var findings []finding

	for _, doc := range documents {
		doc = strings.TrimSpace(doc)
		if doc == "" {
			continue
		}
		var manifest map[string]interface{}
		if err := yaml.Unmarshal([]byte(doc), &manifest); err != nil {
			continue
		}
		if manifest == nil {
			continue
		}
		docFindings := runChecks(filePath, manifest)
		findings = append(findings, docFindings...)
	}

	return findings, nil
}

// runChecks runs all validation checks against a single parsed manifest.
func runChecks(filePath string, manifest map[string]interface{}) []finding {
	var findings []finding

	kind := getString(manifest, "kind")
	name := getNestedString(manifest, "metadata", "name")
	resource := fmt.Sprintf("%s/%s", kind, name)
	if kind == "" {
		resource = "unknown"
	}

	// -----------------------------------------------------------------------
	// Check 1 — deprecated API version
	// -----------------------------------------------------------------------
	apiVersion := getString(manifest, "apiVersion")
	if replacement, deprecated := deprecatedAPIs[apiVersion]; deprecated {
		findings = append(findings, finding{
			file:     filePath,
			resource: resource,
			severity: ERROR,
			check:    "deprecated-api",
			message:  fmt.Sprintf("apiVersion %q is deprecated — use %s", apiVersion, replacement),
		})
	}

	// -----------------------------------------------------------------------
	// Check 2 — missing namespace
	// -----------------------------------------------------------------------
	namespace := getNestedString(manifest, "metadata", "namespace")
	if namespace == "" && kind != "" &&
		kind != "Namespace" &&
		kind != "ClusterRole" &&
		kind != "ClusterRoleBinding" &&
		kind != "CustomResourceDefinition" {
		findings = append(findings, finding{
			file:     filePath,
			resource: resource,
			severity: INFO,
			check:    "missing-namespace",
			message:  "no namespace specified — resource will land in 'default'",
		})
	}

	// -----------------------------------------------------------------------
	// Check 2b — single replica Deployment
	// -----------------------------------------------------------------------
	if kind == "Deployment" {
		replicas := getNestedFloat(manifest, "spec", "replicas")
		if replicas == 1 {
			findings = append(findings, finding{
				file:     filePath,
				resource: resource,
				severity: WARNING,
				check:    "single-replica",
				message:  "Deployment has replicas: 1 — no redundancy, consider replicas: 2 or more",
			})
		}
	}

	// -----------------------------------------------------------------------
	// Checks 3-7 — container-level checks
	// -----------------------------------------------------------------------
	containers := getContainers(manifest, kind)
	for _, container := range containers {
		containerName := getString(container, "name")
		containerResource := fmt.Sprintf("%s/%s[%s]", kind, name, containerName)

		// Check 3 — missing resource requests
		if !hasResourceRequests(container) {
			findings = append(findings, finding{
				file:     filePath,
				resource: containerResource,
				severity: WARNING,
				check:    "missing-resource-requests",
				message:  "no resources.requests defined — scheduler cannot make optimal placement decisions",
			})
		}

		// Check 4 — missing resource limits
		if !hasResourceLimits(container) {
			findings = append(findings, finding{
				file:     filePath,
				resource: containerResource,
				severity: WARNING,
				check:    "missing-resource-limits",
				message:  "no resources.limits defined — pod can consume unlimited node resources",
			})
		}

		// Check 5 — missing livenessProbe
		if _, hasProbe := container["livenessProbe"]; !hasProbe {
			findings = append(findings, finding{
				file:     filePath,
				resource: containerResource,
				severity: WARNING,
				check:    "missing-liveness-probe",
				message:  "no livenessProbe — Kubernetes cannot detect and restart a hung container",
			})
		}

		// Check 6 — missing readinessProbe
		if _, hasProbe := container["readinessProbe"]; !hasProbe {
			findings = append(findings, finding{
				file:     filePath,
				resource: containerResource,
				severity: WARNING,
				check:    "missing-readiness-probe",
				message:  "no readinessProbe — traffic may be sent to a container that is not ready",
			})
		}

		// Check 7 — container running as root
		if isRunningAsRoot(container) {
			findings = append(findings, finding{
				file:     filePath,
				resource: containerResource,
				severity: ERROR,
				check:    "runs-as-root",
				message:  "container may run as root — set securityContext.runAsNonRoot: true",
			})
		}

		// Check 8 — image tag is latest or missing
		image := getString(container, "image")
		if image != "" {
			if strings.HasSuffix(image, ":latest") || !strings.Contains(image, ":") {
				findings = append(findings, finding{
					file:     filePath,
					resource: containerResource,
					severity: WARNING,
					check:    "latest-image-tag",
					message:  fmt.Sprintf("image %q uses :latest or has no tag — pin to a specific version", image),
				})
			}
		}
	}

	return findings
}

// =============================================================================
// Helper functions
// =============================================================================

func getString(m map[string]interface{}, key string) string {
	val, exists := m[key]
	if !exists {
		return ""
	}
	str, ok := val.(string)
	if !ok {
		return ""
	}
	return str
}

func getNestedString(m map[string]interface{}, keys ...string) string {
	current := m
	for i, key := range keys {
		val, exists := current[key]
		if !exists {
			return ""
		}
		if i == len(keys)-1 {
			str, ok := val.(string)
			if !ok {
				return ""
			}
			return str
		}
		next, ok := val.(map[string]interface{})
		if !ok {
			return ""
		}
		current = next
	}
	return ""
}

func getNestedFloat(m map[string]interface{}, keys ...string) float64 {
	current := m
	for i, key := range keys {
		val, exists := current[key]
		if !exists {
			return 0
		}
		if i == len(keys)-1 {
			f, ok := val.(float64)
			if !ok {
				return 0
			}
			return f
		}
		next, ok := val.(map[string]interface{})
		if !ok {
			return 0
		}
		current = next
	}
	return 0
}

func getContainers(manifest map[string]interface{}, kind string) []map[string]interface{} {
	var specPath []string
	switch kind {
	case "Deployment", "DaemonSet", "StatefulSet", "ReplicaSet", "Job":
		specPath = []string{"spec", "template", "spec", "containers"}
	case "Pod":
		specPath = []string{"spec", "containers"}
	default:
		return nil
	}

	current := manifest
	for i, key := range specPath {
		val, exists := current[key]
		if !exists {
			return nil
		}
		if i == len(specPath)-1 {
			containers, ok := val.([]interface{})
			if !ok {
				return nil
			}
			var result []map[string]interface{}
			for _, c := range containers {
				container, ok := c.(map[string]interface{})
				if ok {
					result = append(result, container)
				}
			}
			return result
		}
		next, ok := val.(map[string]interface{})
		if !ok {
			return nil
		}
		current = next
	}
	return nil
}

func hasResourceRequests(container map[string]interface{}) bool {
	resources, ok := container["resources"].(map[string]interface{})
	if !ok {
		return false
	}
	_, hasRequests := resources["requests"]
	return hasRequests
}

func hasResourceLimits(container map[string]interface{}) bool {
	resources, ok := container["resources"].(map[string]interface{})
	if !ok {
		return false
	}
	_, hasLimits := resources["limits"]
	return hasLimits
}

func isRunningAsRoot(container map[string]interface{}) bool {
	sc, ok := container["securityContext"].(map[string]interface{})
	if !ok {
		return true
	}
	runAsNonRoot, ok := sc["runAsNonRoot"].(bool)
	if ok && runAsNonRoot {
		return false
	}
	runAsUser, ok := sc["runAsUser"].(float64)
	if ok && runAsUser == 0 {
		return true
	}
	return false
}

func splitYAMLDocuments(content string) []string {
	return strings.Split(content, "\n---")
}

func printFindingsBySeverity(findings []finding, severity string) {
	var filtered []finding
	for _, f := range findings {
		if f.severity == severity {
			filtered = append(filtered, f)
		}
	}
	if len(filtered) == 0 {
		return
	}
	fmt.Printf("[%s]\n", severity)
	for _, f := range filtered {
		shortPath := f.file
		if idx := strings.Index(f.file, "platform-infra"); idx != -1 {
			shortPath = f.file[idx:]
		}
		fmt.Printf("  %-30s  %s\n", f.check, f.resource)
		fmt.Printf("  %-30s  %s\n", "", shortPath)
		fmt.Printf("  %-30s  %s\n\n", "", f.message)
	}
}

func printJSON(findings []finding) {
	type jsonFinding struct {
		File     string `json:"file"`
		Resource string `json:"resource"`
		Severity string `json:"severity"`
		Check    string `json:"check"`
		Message  string `json:"message"`
	}
	var output []jsonFinding
	for _, f := range findings {
		output = append(output, jsonFinding{
			File:     f.file,
			Resource: f.resource,
			Severity: f.severity,
			Check:    f.check,
			Message:  f.message,
		})
	}
	data, err := json.MarshalIndent(output, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "error marshalling JSON: %v\n", err)
		return
	}
	fmt.Println(string(data))
}
