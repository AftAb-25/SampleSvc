package reusable_steps

import (
	"testing"

	"github.com/gemaraproj/go-gemara"

	"github.com/AftAb-25/SampleSvc/data"
)

func TestNotImplemented(t *testing.T) {
	res, msg, _ := NotImplemented(data.Payload{})
	if res != gemara.NotRun {
		t.Errorf("expected NotRun for NotImplemented, got %v", res)
	}
	if msg != "Not implemented" {
		t.Errorf("expected 'Not implemented' message, got %q", msg)
	}
}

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

	res, _, conf := CheckSecurityContacts(data.Payload{
		HasSecurityDoc:  true,
		SecurityDocPath: "SECURITY.md",
		SecurityDocText: "This document has no contact information.",
	})
	if res != gemara.Failed {
		t.Errorf("expected Failed when contact details missing, got %v", res)
	}
	if conf != gemara.Medium {
		t.Errorf("expected Medium confidence when contact details missing, got %v", conf)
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

	res, _, conf := CheckCVDPolicy(data.Payload{
		HasSecurityDoc:  true,
		SecurityDocPath: "SECURITY.md",
		SecurityDocText: "General project overview.",
	})
	if res != gemara.Failed {
		t.Errorf("expected Failed when disclosure policy missing, got %v", res)
	}
	if conf != gemara.Medium {
		t.Errorf("expected Medium confidence when disclosure policy missing, got %v", conf)
	}
}
