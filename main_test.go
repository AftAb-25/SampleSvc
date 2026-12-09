package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFullVersion(t *testing.T) {
	if got := fullVersion("1.2.3", "dev"); got != "1.2.3-dev" {
		t.Errorf("expected 1.2.3-dev, got %q", got)
	}
	if got := fullVersion("1.2.3", ""); got != "1.2.3" {
		t.Errorf("expected 1.2.3, got %q", got)
	}
}

func TestBuildOrchestrator(t *testing.T) {
	orch, err := buildOrchestrator("0.0.0-test")
	if err != nil {
		t.Fatalf("buildOrchestrator returned unexpected error: %v", err)
	}
	if orch.PluginName != PluginName {
		t.Errorf("expected PluginName %q, got %q", PluginName, orch.PluginName)
	}
	if orch.PluginVersion != "0.0.0-test" {
		t.Errorf("expected PluginVersion 0.0.0-test, got %q", orch.PluginVersion)
	}
}

func TestRunVersionAndDebug(t *testing.T) {
	if err := run([]string{"version"}); err != nil {
		t.Fatalf("version subcommand failed: %v", err)
	}

	tmpDir := t.TempDir()
	// privateer-sdk keeps the target .log file open until process exit, which
	// prevents Windows from unlinking it during t.TempDir() cleanup.
	outDir, err := os.MkdirTemp("", "samplesvc-debug-*")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = os.RemoveAll(outDir)
	})
	passRepo, err := filepath.Abs(filepath.Join("testdata", "sample-repo"))
	if err != nil {
		t.Fatal(err)
	}
	emptyRepo, err := filepath.Abs(filepath.Join("testdata", "empty-repo"))
	if err != nil {
		t.Fatal(err)
	}

	cfgPath := filepath.Join(tmpDir, "config.yml")
	cfgContent := fmt.Sprintf(`loglevel: info
write-directory: %q
write: true
output: yaml
targets:
  pass-repo:
    plugin: local/SampleSvc
    policy:
      catalogs:
        - osps-baseline
      applicability:
        - maturity-1
        - maturity-2
    vars:
      repo_path: %q
  fail-repo:
    plugin: local/SampleSvc
    policy:
      catalogs:
        - osps-baseline
      applicability:
        - maturity-1
        - maturity-2
    vars:
      repo_path: %q
`, outDir, passRepo, emptyRepo)

	if err := os.WriteFile(cfgPath, []byte(cfgContent), 0644); err != nil {
		t.Fatal(err)
	}

	if err := run([]string{"debug", "-c", cfgPath, "--target", "pass-repo", "-l", "info"}); err != nil {
		t.Fatalf("debug pass-repo failed: %v", err)
	}
	passYAML, err := os.ReadFile(filepath.Join(outDir, "pass-repo", "pass-repo.yaml"))
	if err != nil {
		t.Fatalf("expected pass-repo.yaml output: %v", err)
	}
	passText := string(passYAML)
	if !strings.Contains(passText, "Found vulnerability disclosure policy in SECURITY.md") {
		t.Errorf("expected CVD policy pass message in pass-repo.yaml")
	}
	if !strings.Contains(passText, "Found security contact details in SECURITY.md") {
		t.Errorf("expected security contacts pass message in pass-repo.yaml")
	}
	if !strings.Contains(passText, "Not implemented") {
		t.Errorf("expected Not implemented entries in pass-repo.yaml")
	}

	if err := run([]string{"debug", "-c", cfgPath, "--target", "fail-repo", "-l", "info"}); err != nil {
		t.Fatalf("debug fail-repo failed: %v", err)
	}
	failYAML, err := os.ReadFile(filepath.Join(outDir, "fail-repo", "fail-repo.yaml"))
	if err != nil {
		t.Fatalf("expected fail-repo.yaml output: %v", err)
	}
	failText := string(failYAML)
	if !strings.Contains(failText, "No SECURITY.md found to document a vulnerability disclosure policy") {
		t.Errorf("expected CVD failure message in fail-repo.yaml")
	}
	if !strings.Contains(failText, "No SECURITY.md found in repository root or .github/") {
		t.Errorf("expected security contacts failure message in fail-repo.yaml")
	}
}
