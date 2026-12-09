package reusable_steps

import (
	"testing"

	"github.com/gemaraproj/go-gemara"

	"github.com/AftAb-25/SampleSvc/data"
)

func TestCheckSecurityContacts(t *testing.T) {
	res, _, _ := CheckSecurityContacts(data.Payload{HasSecurityDoc: false})
	if res != gemara.Failed {
		t.Errorf("expected Failed when SECURITY.md missing, got %v", res)
	}

	res, _, _ = CheckSecurityContacts(data.Payload{
		HasSecurityDoc:  true,
		SecurityDocPath: "SECURITY.md",
		SecurityDocText: "Report bugs to security@example.com",
	})
	if res != gemara.Passed {
		t.Errorf("expected Passed when contact email present, got %v", res)
	}
}

func TestCheckCVDPolicy(t *testing.T) {
	res, _, _ := CheckCVDPolicy(data.Payload{HasSecurityDoc: false})
	if res != gemara.Failed {
		t.Errorf("expected Failed when SECURITY.md missing, got %v", res)
	}

	res, _, _ = CheckCVDPolicy(data.Payload{
		HasSecurityDoc:  true,
		SecurityDocPath: "SECURITY.md",
		SecurityDocText: "Coordinated vulnerability disclosure with 48h response.",
	})
	if res != gemara.Passed {
		t.Errorf("expected Passed when disclosure policy present, got %v", res)
	}
}
