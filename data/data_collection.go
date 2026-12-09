package data

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/privateerproj/privateer-sdk/config"
)

// Payload holds the target repository metadata and documentation loaded for evaluation.
type Payload struct {
	Config          *config.Config
	RepoPath        string
	HasSecurityDoc  bool
	SecurityDocPath string
	SecurityDocText string
}

// Loader validates repo_path and reads repository documentation needed by evaluation steps.
func Loader(cfg *config.Config) (payload any, err error) {
	repoPath := cfg.GetString("repo_path")
	if repoPath == "" {
		return nil, fmt.Errorf("repo_path is required")
	}
	info, err := os.Stat(repoPath)
	if err != nil {
		return nil, fmt.Errorf("checking repo_path %q: %w", repoPath, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("repo_path %q is not a directory", repoPath)
	}

	p := Payload{
		Config:   cfg,
		RepoPath: repoPath,
	}

	candidates := []string{
		"SECURITY.md",
		"security.md",
		filepath.Join(".github", "SECURITY.md"),
		filepath.Join(".github", "security.md"),
	}
	for _, rel := range candidates {
		full := filepath.Join(repoPath, rel)
		content, err := os.ReadFile(full)
		if err == nil {
			p.HasSecurityDoc = true
			p.SecurityDocPath = rel
			p.SecurityDocText = string(content)
			break
		}
	}

	return p, nil
}
