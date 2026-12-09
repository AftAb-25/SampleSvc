package evaluation_plans

import (
	"github.com/gemaraproj/go-gemara"

	"github.com/AftAb-25/SampleSvc/data"
	"github.com/AftAb-25/SampleSvc/evaluation_plans/reusable_steps"
)

// TypedStep is the signature every step in this plugin uses. It receives the
// plugin's own data.Payload rather than an untyped any; the SDK's typed
// registration helpers (pluginkit.AddEvaluationSuiteTyped and
// ...TypedForAllCatalogs) adapt it to gemara.AssessmentStep. Always register
// through those helpers: wrapping a step in a local closure erases its
// function name from the evaluation log.
type TypedStep func(data.Payload) (gemara.Result, string, gemara.ConfidenceLevel)

var (
	// Add more entries here if other catalogs or catalog versions are adopted by the plugin
	// Then use pluginkit.AddEvaluationSuiteTyped to make these available to the user
	// Exported so package main can reference it. snake_case preserves the
	// catalog id's casing, and most ids are lowercase, so the Suite_ prefix
	// is what guarantees the identifier is exported.
	Suite_osps_baseline = map[string][]TypedStep{
		// For best results, ensure every assessment id is represented in this map
		"OSPS-SA-01.01": {
			/* When the project has made a release, the project documentation MUST
			include design documentation demonstrating all actions and actors
			within the system.
			*/
			reusable_steps.NotImplemented,
		},
		"OSPS-SA-02.01": {
			/* When the project has made a release, the project documentation MUST
			include descriptions of all external software interfaces of the
			released software assets.
			*/
			reusable_steps.NotImplemented,
		},
		"OSPS-SA-03.01": {
			/* When the project has made a release, the project MUST perform a
			security assessment to understand the most likely and impactful
			potential security problems that could occur within the software.
			*/
			reusable_steps.NotImplemented,
		},
		"OSPS-SA-03.02": {
			/* When the project has made a release, the project MUST perform a threat
			modeling and attack surface analysis to understand and protect against
			attacks on critical code paths, functions, and interactions within the
			system.
			*/
			reusable_steps.NotImplemented,
		},
		"OSPS-VM-01.01": {
			/* While active, the project documentation MUST
			include a policy for coordinated vulnerability disclosure (CVD), with a clear
			timeframe for response.
			*/
			reusable_steps.CheckCVDPolicy,
		},
		"OSPS-VM-02.01": {
			/* While active, the project documentation MUST contain
			security contacts.
			*/
			reusable_steps.CheckSecurityContacts,
		},
		"OSPS-VM-03.01": {
			/* While active, the project documentation MUST
			provide a means for private vulnerability reporting directly to
			the security contacts within the project.
			*/
			reusable_steps.NotImplemented,
		},
		"OSPS-VM-04.01": {
			/* While active, the project documentation MUST
			publicly publish data about discovered vulnerabilities.
			*/
			reusable_steps.NotImplemented,
		},
		"OSPS-VM-04.02": {
			/* While active, any vulnerabilities in the
			software components not affecting the project MUST be accounted for
			in a VEX document, augmenting the vulnerability report with
			non-exploitability details.
			*/
			reusable_steps.NotImplemented,
		},
		"OSPS-VM-05.01": {
			/* While active, the project documentation MUST include a policy that
			defines a threshold for remediation of SCA findings related to
			vulnerabilities and licenses.
			*/
			reusable_steps.NotImplemented,
		},
		"OSPS-VM-05.02": {
			/* While active, the project documentation MUST include a policy to
			address SCA violations prior to any release.
			*/
			reusable_steps.NotImplemented,
		},
		"OSPS-VM-05.03": {
			/* While active, all changes to the project's codebase MUST be
			automatically evaluated against a documented policy for malicious
			dependencies and known vulnerabilities in dependencies, then blocked
			in the event of violations, except when declared and suppressed as
			non-exploitable.
			*/
			reusable_steps.NotImplemented,
		},
		"OSPS-VM-06.01": {
			/* While active, the project documentation MUST include a policy that
			defines a threshold for remediation of SAST findings.
			*/
			reusable_steps.NotImplemented,
		},
		"OSPS-VM-06.02": {
			/* While active, all changes to the project's codebase MUST be
			automatically evaluated against a documented policy for security
			weaknesses and blocked in the event of violations except when declared
			and suppressed as non-exploitable.
			*/
			reusable_steps.NotImplemented,
		},
	}
)
