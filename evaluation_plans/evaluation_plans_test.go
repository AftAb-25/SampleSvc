package evaluation_plans

import (
	"path/filepath"
	"testing"

	"github.com/gemaraproj/go-gemara"
	"github.com/privateerproj/privateer-sdk/config"

	"github.com/AftAb-25/SampleSvc/data"
)

func TestSuiteOSPSBaselineWiring(t *testing.T) {
	expectedIDs := []string{
		"OSPS-SA-01.01",
		"OSPS-SA-02.01",
		"OSPS-SA-03.01",
		"OSPS-SA-03.02",
		"OSPS-VM-01.01",
		"OSPS-VM-02.01",
		"OSPS-VM-03.01",
		"OSPS-VM-04.01",
		"OSPS-VM-04.02",
		"OSPS-VM-05.01",
		"OSPS-VM-05.02",
		"OSPS-VM-05.03",
		"OSPS-VM-06.01",
		"OSPS-VM-06.02",
	}

	for _, id := range expectedIDs {
		steps, ok := Suite_osps_baseline[id]
		if !ok {
			t.Errorf("missing requirement %s in Suite_osps_baseline", id)
			continue
		}
		if len(steps) == 0 || steps[0] == nil {
			t.Errorf("requirement %s has no registered step", id)
		}
	}

	rawPass, err := data.Loader(&config.Config{Vars: map[string]any{"repo_path": filepath.Join("..", "testdata", "sample-repo")}})
	if err != nil {
		t.Fatalf("loading sample-repo failed: %v", err)
	}
	passPayload := rawPass.(data.Payload)

	for _, id := range []string{"OSPS-VM-01.01", "OSPS-VM-02.01"} {
		res, _, _ := Suite_osps_baseline[id][0](passPayload)
		if res != gemara.Passed {
			t.Errorf("expected %s to pass for sample-repo, got %v", id, res)
		}
	}

	rawFail, err := data.Loader(&config.Config{Vars: map[string]any{"repo_path": filepath.Join("..", "testdata", "empty-repo")}})
	if err != nil {
		t.Fatalf("loading empty-repo failed: %v", err)
	}
	failPayload := rawFail.(data.Payload)

	for _, id := range []string{"OSPS-VM-01.01", "OSPS-VM-02.01"} {
		res, _, _ := Suite_osps_baseline[id][0](failPayload)
		if res != gemara.Failed {
			t.Errorf("expected %s to fail for empty-repo, got %v", id, res)
		}
	}
}
