package main

import (
	"embed"
	"fmt"
	"os"

	"github.com/AftAb-25/SampleSvc/data"
	"github.com/AftAb-25/SampleSvc/evaluation_plans"

	"github.com/gemaraproj/go-gemara"

	"github.com/privateerproj/privateer-sdk/command"
	"github.com/privateerproj/privateer-sdk/config"
	"github.com/privateerproj/privateer-sdk/pluginkit"
	"github.com/privateerproj/privateer-sdk/shared"
)

var (
	// Version is to be replaced at build time by the associated tag
	Version = "0.0.0"
	// VersionPostfix is a marker for the version such as "dev", "beta", "rc", etc.
	VersionPostfix = "dev"
	// GitCommitHash is the commit at build time
	GitCommitHash = ""
	// BuiltAt is the actual build datetime
	BuiltAt = ""

	PluginName = "SampleSvc"
	// RequiredVars are config vars the loader cannot run without. The SDK
	// refuses to run when one is missing, so steps never see a partial payload.
	RequiredVars = []string{"repo_path"}

	//go:embed data/catalogs
	files   embed.FS
	dataDir = "data/catalogs"
)

func fullVersion(version, postfix string) string {
	if postfix != "" {
		return fmt.Sprintf("%s-%s", version, postfix)
	}
	return version
}

func buildOrchestrator(version string) (*pluginkit.EvaluationOrchestrator, error) {
	orchestrator := &pluginkit.EvaluationOrchestrator{
		PluginName:    PluginName,
		PluginVersion: version,
		PluginUri:     "github.com/AftAb-25/SampleSvc",
		// Publisher and License are inert at run time and required only to publish
		// to grc.store: Publisher is your grc.store namespace, License an SPDX expression.
		Publisher: "",
		License:   "",
	}
	orchestrator.AddLoader(data.Loader)

	// Identifies what was evaluated in the log's target field, e.g. from
	// c.Vars. Any field left empty falls back to the service name.
	orchestrator.AddTargetBuilder(func(c *config.Config) gemara.Resource {
		return gemara.Resource{
			Name: c.GetString("repo_path"),
		}
	})

	if err := orchestrator.AddReferenceCatalogs(dataDir, files); err != nil {
		return nil, fmt.Errorf("error loading catalog: %w", err)
	}

	orchestrator.AddRequiredVars(RequiredVars)

	// Typed registration: the SDK asserts the payload type once and keeps each
	// step's function name in the results, so steps need no payload guard.
	if err := pluginkit.AddEvaluationSuiteTyped(orchestrator, "osps-baseline", nil, evaluation_plans.Suite_osps_baseline); err != nil {
		return nil, fmt.Errorf("error adding evaluation suite: %w", err)
	}

	return orchestrator, nil
}

func run(args []string) error {
	version := fullVersion(Version, VersionPostfix)
	orchestrator, err := buildOrchestrator(version)
	if err != nil {
		return err
	}

	runCmd := command.NewPluginCommands(
		PluginName,
		version,
		GitCommitHash,
		BuiltAt,
		orchestrator,
	)
	if args != nil {
		runCmd.SetArgs(args)
	}
	return runCmd.Execute()
}

func main() {
	if err := run(nil); err != nil {
		fmt.Printf("%v\n", err)
		os.Exit(shared.InternalError)
	}
}
