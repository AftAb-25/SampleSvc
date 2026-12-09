package reusable_steps

import (
	"fmt"
	"strings"

	"github.com/gemaraproj/go-gemara"

	"github.com/AftAb-25/SampleSvc/data"
)

// NotImplemented is a placeholder step. It reports NotRun so a requirement that
// has not been implemented yet is visible in the results without counting as a
// pass or a failure. Replace it with real steps.
func NotImplemented(payload data.Payload) (result gemara.Result, message string, confidence gemara.ConfidenceLevel) {
	return gemara.NotRun, "Not implemented", confidence
}

// CheckSecurityContacts verifies that the repository provides a security policy
// document containing security contact or vulnerability reporting information.
func CheckSecurityContacts(payload data.Payload) (gemara.Result, string, gemara.ConfidenceLevel) {
	if !payload.HasSecurityDoc {
		return gemara.Failed, "No SECURITY.md found in repository root or .github/", gemara.High
	}
	lower := strings.ToLower(payload.SecurityDocText)
	if strings.Contains(lower, "@") || strings.Contains(lower, "advisories") || strings.Contains(lower, "security") {
		return gemara.Passed, fmt.Sprintf("Found security contact details in %s", payload.SecurityDocPath), gemara.High
	}
	return gemara.Failed, fmt.Sprintf("%s exists but does not appear to include security contact details", payload.SecurityDocPath), gemara.Medium
}

// CheckCVDPolicy verifies that the repository documents a coordinated vulnerability
// disclosure process and response expectation.
func CheckCVDPolicy(payload data.Payload) (gemara.Result, string, gemara.ConfidenceLevel) {
	if !payload.HasSecurityDoc {
		return gemara.Failed, "No SECURITY.md found to document a vulnerability disclosure policy", gemara.High
	}
	lower := strings.ToLower(payload.SecurityDocText)
	if strings.Contains(lower, "disclosure") || strings.Contains(lower, "vulnerabilit") || strings.Contains(lower, "response") {
		return gemara.Passed, fmt.Sprintf("Found vulnerability disclosure policy in %s", payload.SecurityDocPath), gemara.Medium
	}
	return gemara.Failed, fmt.Sprintf("%s does not describe a vulnerability disclosure policy", payload.SecurityDocPath), gemara.Medium
}
