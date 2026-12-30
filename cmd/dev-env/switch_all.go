// Copyright (c) 2025 Gizzahub
// SPDX-License-Identifier: MIT

package devenv

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"

	corecli "github.com/gizzahub/gzh-cli-core/cli"
	"github.com/gizzahub/gzh-cli-dev-env/pkg/environment"
)

// switchAllOptions contains options for the switch-all command.
type switchAllOptions struct {
	env         string
	fromFile    string
	dryRun      bool
	force       bool
	interactive bool
	parallel    bool
	timeout     time.Duration
}

// newSwitchAllCmd creates the switch-all command.
func newSwitchAllCmd() *cobra.Command {
	opts := &switchAllOptions{
		timeout: 5 * time.Minute,
	}

	cmd := &cobra.Command{
		Use:   "switch-all",
		Short: "Switch multiple development environments",
		Long: `Switch multiple cloud services and development environments to a target state.

This command switches the configured services:
- AWS managed profile selection and configuration-file regions (AccountID switching unsupported)
- GCP projects and accounts
- Azure subscriptions and tenants
- Docker contexts
- Kubernetes clusters and namespaces
- SSH configurations

AWS switching changes local configuration; it does not log in or change parent-shell
environment variables. Conflicting AWS_PROFILE or region environment overrides
and nonempty AccountID requests are rejected before AWS changes.

On failure, rollback is attempted. Rollback can also fail and changes may remain;
inspect the reported switching and rollback errors.

Examples:
  # Switch to production environment
  gz dev-env switch-all --env production

  # Preview changes without applying
  gz dev-env switch-all --env production --dry-run

  # Switch using environment file
  gz dev-env switch-all --from-file production.yaml

  # Interactive environment selection
  gz dev-env switch-all --interactive

  # Force switch without confirmation
  gz dev-env switch-all --env dev --force`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return opts.run(cmd.Context())
		},
	}

	cmd.Flags().StringVar(&opts.env, "env", "", "Environment name to switch to")
	cmd.Flags().StringVar(&opts.fromFile, "from-file", "", "Environment configuration file")
	cmd.Flags().BoolVar(&opts.dryRun, "dry-run", false, "Preview changes without applying")
	cmd.Flags().BoolVar(&opts.force, "force", false, "Force switch without confirmation")
	cmd.Flags().BoolVar(&opts.interactive, "interactive", false, "Interactive environment selection")
	cmd.Flags().BoolVar(&opts.parallel, "parallel", false, "Enable parallel service switching")
	cmd.Flags().DurationVar(&opts.timeout, "timeout", opts.timeout, "Operation timeout")

	// Make env and from-file mutually exclusive
	cmd.MarkFlagsMutuallyExclusive("env", "from-file", "interactive")

	corecli.DeclareTextOutput(cmd)
	return cmd
}

// run executes the switch-all command.
func (opts *switchAllOptions) run(ctx context.Context) error {
	// Load environment configuration
	env, err := opts.loadEnvironment()
	if err != nil {
		return fmt.Errorf("failed to load environment: %w", err)
	}

	// Initialize environment switcher
	switcher := environment.NewEnvironmentSwitcher()

	// Register service switchers
	if err := opts.registerServiceSwitchers(switcher); err != nil {
		return fmt.Errorf("failed to register service switchers: %w", err)
	}

	// Set up progress reporting
	switcher.SetProgressCallback(opts.reportProgress)

	// Prepare switch options (--force is CLI confirmation only, not a library option)
	switchOptions := environment.SwitchOptions{
		DryRun:          opts.dryRun,
		Parallel:        opts.parallel,
		RollbackOnError: true,
		Timeout:         opts.timeout,
	}

	// Confirm operation if not forced or dry-run
	if !opts.force && !opts.dryRun {
		if err := opts.confirmSwitch(env); err != nil {
			return err
		}
	}

	// Create context with timeout
	ctx, cancel := context.WithTimeout(ctx, opts.timeout)
	defer cancel()

	// Perform the switch
	fmt.Printf("🔄 Switching to environment: %s\n", env.Name)
	if opts.dryRun {
		fmt.Println("👁️  DRY-RUN MODE: No changes will be made")
	}

	result, err := switcher.SwitchEnvironment(ctx, env, switchOptions)
	return opts.finishSwitch(env.Name, result, err)
}

// finishSwitch는 반환 오류보다 먼저 사용 가능한 전환·롤백 결과를 표시한다.
func (opts *switchAllOptions) finishSwitch(name string, result *environment.SwitchResult, switchErr error) error {
	if result != nil {
		opts.displayResults(result)
	}
	if switchErr != nil {
		return fmt.Errorf("environment switch failed: %w", switchErr)
	}
	if result == nil {
		return fmt.Errorf("environment switch returned no result")
	}

	if !result.Success {
		return fmt.Errorf("environment switch completed with errors")
	}

	fmt.Printf("✅ Successfully switched to environment: %s\n", name)
	return nil
}

// loadEnvironment loads the environment configuration.
func (opts *switchAllOptions) loadEnvironment() (*environment.Environment, error) {
	var data []byte
	var err error

	switch {
	case opts.interactive:
		return opts.selectEnvironmentInteractively()
	case opts.fromFile != "":
		data, err = os.ReadFile(opts.fromFile)
		if err != nil {
			return nil, fmt.Errorf("failed to read environment file %s: %w", opts.fromFile, err)
		}
	case opts.env != "":
		envFile := opts.findEnvironmentFile(opts.env)
		if envFile == "" {
			return nil, fmt.Errorf("environment '%s' not found", opts.env)
		}
		data, err = os.ReadFile(envFile)
		if err != nil {
			return nil, fmt.Errorf("failed to read environment file %s: %w", envFile, err)
		}
	default:
		return nil, fmt.Errorf("must specify --env, --from-file, or --interactive")
	}

	env, err := environment.LoadEnvironment(data)
	if err != nil {
		return nil, fmt.Errorf("failed to parse environment configuration: %w", err)
	}

	return env, nil
}

// findEnvironmentFile finds the environment configuration file.
func (opts *switchAllOptions) findEnvironmentFile(envName string) string {
	// Search paths for environment files
	searchPaths := []string{
		filepath.Join(os.Getenv("HOME"), ".gzh", "dev-env", "environments"),
		filepath.Join(".", "environments"),
		".",
	}

	extensions := []string{".yaml", ".yml"}

	for _, searchPath := range searchPaths {
		for _, ext := range extensions {
			filename := filepath.Join(searchPath, envName+ext)
			if _, err := os.Stat(filename); err == nil {
				return filename
			}
		}
	}

	return ""
}

// selectEnvironmentInteractively allows interactive environment selection.
func (opts *switchAllOptions) selectEnvironmentInteractively() (*environment.Environment, error) {
	// Find available environments
	environments, err := opts.findAvailableEnvironments()
	if err != nil {
		return nil, fmt.Errorf("failed to find available environments: %w", err)
	}

	if len(environments) == 0 {
		return nil, fmt.Errorf("no environments found")
	}

	// Display available environments
	fmt.Println("Available environments:")
	for i, env := range environments {
		fmt.Printf("  %d. %s", i+1, env.Name)
		if env.Description != "" {
			fmt.Printf(" - %s", env.Description)
		}
		fmt.Println()
	}

	// Get user selection
	fmt.Print("Select environment (1-", len(environments), "): ")
	var selection int
	if _, err := fmt.Scanf("%d", &selection); err != nil {
		return nil, fmt.Errorf("invalid selection: %w", err)
	}

	if selection < 1 || selection > len(environments) {
		return nil, fmt.Errorf("selection out of range")
	}

	return &environments[selection-1], nil
}

// findAvailableEnvironments finds all available environment configurations.
func (opts *switchAllOptions) findAvailableEnvironments() ([]environment.Environment, error) {
	envDir := filepath.Join(os.Getenv("HOME"), ".gzh", "dev-env", "environments")

	entries, err := os.ReadDir(envDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read environments directory: %w", err)
	}

	environments := make([]environment.Environment, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		filename := entry.Name()
		if !isYAMLFile(filename) {
			continue
		}

		filepath := filepath.Join(envDir, filename)
		data, err := os.ReadFile(filepath)
		if err != nil {
			continue // Skip files that can't be read
		}

		env, err := environment.LoadEnvironment(data)
		if err != nil {
			continue // Skip invalid environment files
		}

		environments = append(environments, *env)
	}

	return environments, nil
}

// isYAMLFile checks if a filename has a YAML extension.
func isYAMLFile(filename string) bool {
	ext := filepath.Ext(filename)
	return ext == ".yaml" || ext == ".yml"
}

// registerServiceSwitchers registers all available service switchers.
func (opts *switchAllOptions) registerServiceSwitchers(switcher *environment.EnvironmentSwitcher) error {
	// Register AWS switcher
	awsSwitcher := &AWSSwitcher{}
	switcher.RegisterServiceSwitcher("aws", awsSwitcher)

	// Register GCP switcher
	gcpSwitcher := &GCPSwitcher{}
	switcher.RegisterServiceSwitcher("gcp", gcpSwitcher)

	// Register Azure switcher
	azureSwitcher := &AzureSwitcher{}
	switcher.RegisterServiceSwitcher("azure", azureSwitcher)

	// Register Docker switcher
	dockerSwitcher := &DockerSwitcher{}
	switcher.RegisterServiceSwitcher("docker", dockerSwitcher)

	// Register Kubernetes switcher
	kubernetesSwitcher := &KubernetesSwitcher{}
	switcher.RegisterServiceSwitcher("kubernetes", kubernetesSwitcher)

	// Register SSH switcher
	sshSwitcher := &SSHSwitcher{}
	switcher.RegisterServiceSwitcher("ssh", sshSwitcher)

	return nil
}

// confirmSwitch asks for user confirmation.
func (opts *switchAllOptions) confirmSwitch(env *environment.Environment) error {
	fmt.Printf("🔄 About to switch to environment: %s\n", env.Name)
	if env.Description != "" {
		fmt.Printf("   Description: %s\n", env.Description)
	}

	services := env.GetServiceNames()
	fmt.Printf("   Services: %v\n", services)

	fmt.Print("Continue? [y/N]: ")
	var response string
	fmt.Scanln(&response)

	if response != "y" && response != "Y" && response != "yes" {
		return fmt.Errorf("operation canceled by user")
	}

	return nil
}

// reportProgress reports switching progress.
func (opts *switchAllOptions) reportProgress(progress environment.SwitchProgress) {
	percentage := float64(progress.CompletedServices) / float64(progress.TotalServices) * 100
	fmt.Printf("⏳ Progress: %.1f%% (%d/%d) - %s\n",
		percentage,
		progress.CompletedServices,
		progress.TotalServices,
		progress.Status)

	if progress.CurrentService != "" {
		fmt.Printf("   Current: %s\n", progress.CurrentService)
	}
}

// displayResults displays the switching results.
func (opts *switchAllOptions) displayResults(result *environment.SwitchResult) {
	fmt.Printf("\n📊 Switch Results:\n")
	fmt.Printf("   Duration: %v\n", result.Duration)
	fmt.Printf("   Success: %v\n", result.Success)

	if len(result.SwitchedServices) > 0 {
		fmt.Printf("   ✅ Switched: %v\n", result.SwitchedServices)
	}

	if len(result.FailedServices) > 0 {
		fmt.Printf("   ❌ Failed: %v\n", result.FailedServices)
	}

	if result.RollbackPerformed {
		fmt.Printf("   🔄 Rollback: Attempted (inspect errors; restoration is not guaranteed)\n")
	}

	if len(result.Errors) > 0 {
		fmt.Printf("\n❌ Errors:\n")
		for _, err := range result.Errors {
			fmt.Printf("   [%s] %s: %s\n", err.Time.Format("15:04:05"), err.Service, err.Error)
		}
	}
}
