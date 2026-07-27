package main

import (
	"flag"
	"testing"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/webhook"
)

func TestParseFlagsWithGoFlagSetAppliesOverrides(t *testing.T) {
	t.Parallel()

	goFlagSet := flag.NewFlagSet("test", flag.ContinueOnError)
	cfg, err := parseFlagsWithGoFlagSet([]string{
		"--metrics-bind-address=:9090",
		"--health-probe-bind-address=0",
		"--leader-elect=true",
		"--namespace=tenant-a",
		"--watch-filter=test-cluster",
		"--webhook-cert-path=/tmp/certs",
		"--webhook-cert-name=serving.crt",
		"--webhook-cert-key=serving.key",
		"--enable-http2=true",
	}, goFlagSet)
	if err != nil {
		t.Fatalf("parseFlagsWithGoFlagSet() error = %v", err)
	}

	if cfg.metricsAddr != ":9090" {
		t.Fatalf("metricsAddr = %q, want %q", cfg.metricsAddr, ":9090")
	}
	if cfg.probeAddr != "0" {
		t.Fatalf("probeAddr = %q, want %q", cfg.probeAddr, "0")
	}
	if !cfg.enableLeaderElection {
		t.Fatal("enableLeaderElection = false, want true")
	}
	if cfg.watchNamespace != "tenant-a" {
		t.Fatalf("watchNamespace = %q, want %q", cfg.watchNamespace, "tenant-a")
	}
	if cfg.watchFilter != "test-cluster" {
		t.Fatalf("watchFilter = %q, want %q", cfg.watchFilter, "test-cluster")
	}
	if cfg.webhookCertPath != "/tmp/certs" {
		t.Fatalf("webhookCertPath = %q, want %q", cfg.webhookCertPath, "/tmp/certs")
	}
	if cfg.webhookCertName != "serving.crt" {
		t.Fatalf("webhookCertName = %q, want %q", cfg.webhookCertName, "serving.crt")
	}
	if cfg.webhookCertKey != "serving.key" {
		t.Fatalf("webhookCertKey = %q, want %q", cfg.webhookCertKey, "serving.key")
	}
	if !cfg.enableHTTP2 {
		t.Fatal("enableHTTP2 = false, want true")
	}
}

// Secrets must bypass the manager cache: the provider only holds `get` on Secrets, and a
// cached read would start a cluster-wide list/watch informer that RBAC rejects.
func TestNewManagerOptionsDisablesSecretCache(t *testing.T) {
	t.Parallel()

	options := newManagerOptions(managerConfig{}, runtime.NewScheme(), webhook.Options{})

	if options.Client.Cache == nil {
		t.Fatal("options.Client.Cache = nil, want cache options disabling Secrets")
	}

	for _, obj := range options.Client.Cache.DisableFor {
		if _, ok := obj.(*corev1.Secret); ok {
			return
		}
	}

	t.Fatalf("options.Client.Cache.DisableFor = %v, want it to contain *corev1.Secret", options.Client.Cache.DisableFor)
}
