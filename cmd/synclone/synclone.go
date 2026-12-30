// Copyright (c) 2026 Gizzahub
// SPDX-License-Identifier: MIT

package synclone

import (
	"context"
	"errors"
	"fmt"

	"github.com/spf13/cobra"

	corecli "github.com/gizzahub/gzh-cli-core/cli"
	"github.com/gizzahub/gzh-cli/internal/app"
	"github.com/gizzahub/gzh-cli/internal/config"
	gerrors "github.com/gizzahub/gzh-cli/internal/errors"
	pkgconfig "github.com/gizzahub/gzh-cli/pkg/config"
	"github.com/gizzahub/gzh-cli/pkg/github"
	"github.com/gizzahub/gzh-cli/pkg/gitlab"
)

type syncCloneOptions struct {
	configFile     string
	useConfig      bool
	useGZHConfig   bool
	strategy       string
	providerFilter string
	parallel       int
	maxRetries     int
	resume         bool
	progressMode   string
	cleanupOrphans bool
}

// legacySyncloneProviderDeprecation returns the cobra Deprecated message for
// provider-specific synclone subcommands (github/gitlab/gitea), pointing users
// at the unified forge path.
func legacySyncloneProviderDeprecation(provider string) string {
	return fmt.Sprintf("use 'gz synclone forge --provider %s' instead", provider)
}

func defaultSyncCloneOptions() *syncCloneOptions {
	return &syncCloneOptions{
		strategy:       "reset",
		parallel:       10,
		maxRetries:     3,
		progressMode:   "bar",
		cleanupOrphans: false,
	}
}

// NewSyncCloneCmd creates a new cobra command for synchronous repository cloning.
// This command enables cloning multiple repositories from various Git hosting
// services including GitHub, GitLab, Gitea, and Gogs using configuration files
// or command-line flags.
//
// ctx를 받지 않는다. 예전에는 받았지만 RunE가 cmd.Context()를 쓰게 되면서
// 쓰이지 않게 되었고, 애초에 준 쪽(register.go)이 넣던 값은 취소되지 않는
// context.Background()였다. 남겨 두면 진짜 맥락처럼 보인다.
//
// Returns a configured cobra.Command ready for execution.
func NewSyncCloneCmd(appCtx *app.AppContext) *cobra.Command {
	return newSyncCloneCmdWithRunner(appCtx, nil)
}

// cloneTargetRunner는 호출별 시험 경계이며 전역 provider 실행 상태를 바꾸지 않는다.
type cloneTargetRunner func(context.Context, pkgconfig.BulkCloneTarget, string) error

func newSyncCloneCmdWithRunner(appCtx *app.AppContext, runner cloneTargetRunner) *cobra.Command {
	o := defaultSyncCloneOptions()
	if runner == nil {
		runner = o.executeProviderCloning
	}

	cmd := &cobra.Command{
		Use:          "synclone",
		Short:        "Synchronize and clone repositories from multiple Git hosting services",
		SilenceUsage: true,
		Long: `Synchronize and clone multiple repositories from various Git hosting services.

You can use a configuration file (synclone.yaml) to define multiple organizations
and their settings. This command will process all repository roots defined in the
configuration file regardless of the provider (GitHub, GitLab, Gitea).

When targeting an organization, a gzh.yaml file will be created in the target directory
containing the repository list for future reference and synchronization.

For provider-specific operations, use the subcommands (github, gitlab, etc.).`,
		// run()은 위치 인자를 쓰지 않는다. 받아 주면 `gz synclone githb` 같은
		// 오타가 설정 파일 전체 동기화로 이어진다.
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			// 붙잡아 둔 ctx가 아니라 cmd.Context()를 쓴다. register.go가
			// NewSyncCloneCmd에 context.Background()를 주기 때문에
			// (registry.Provider의 Command()에 ctx 자리가 없다) 그것을
			// 쓰면 취소가 오지 않는다. 아래 run()에서 대상마다 확인하는
			// ctx.Done()이 통째로 죽어 있었고, 수백 개를 받는 도중에
			// Ctrl+C를 눌러도 끝까지 갔다.
			return o.runWithCentralConfigServiceUsing(cmd.Context(), runner)
		},
	}

	cmd.Flags().StringVarP(&o.configFile, "config", "c", o.configFile, "Path to config file")
	cmd.Flags().BoolVar(&o.useConfig, "use-config", false, "Use config file from standard locations")
	cmd.Flags().BoolVar(&o.useGZHConfig, "use-gzh-config", false, "Use gzh.yaml configuration format")
	cmd.Flags().StringVarP(&o.strategy, "strategy", "s", o.strategy, "Sync strategy: reset, pull, or fetch")
	cmd.Flags().StringVar(&o.providerFilter, "provider", "", "Filter by provider: github, gitlab, gitea")
	cmd.Flags().IntVarP(&o.parallel, "parallel", "p", o.parallel, "Number of parallel workers for cloning")
	cmd.Flags().IntVar(&o.maxRetries, "max-retries", o.maxRetries, "Maximum retry attempts for failed operations")
	cmd.Flags().BoolVar(&o.resume, "resume", false, "Resume interrupted clone operation from saved state")
	cmd.Flags().StringVar(&o.progressMode, "progress-mode", o.progressMode, "Progress display mode: bar, dots, spinner, quiet")
	cmd.Flags().BoolVar(&o.cleanupOrphans, "cleanup-orphans", o.cleanupOrphans, "Remove directories not present in the organization's repositories")

	// Mark flags as mutually exclusive
	cmd.MarkFlagsMutuallyExclusive("config", "use-config", "use-gzh-config")

	cmd.AddCommand(newSyncCloneConfigCmd(appCtx))
	cmd.AddCommand(newSyncCloneForgeCmd(appCtx))
	cmd.AddCommand(newSyncCloneGiteaCmd(appCtx))
	cmd.AddCommand(newSyncCloneGithubCmd(appCtx))
	cmd.AddCommand(newSyncCloneGitlabCmd(appCtx))
	cmd.AddCommand(newSyncCloneValidateCmd(appCtx))
	cmd.AddCommand(newSyncCloneStateCmd(appCtx))

	corecli.DeclareTextOutput(cmd)
	return cmd
}

func (o *syncCloneOptions) run(ctx context.Context, _ *cobra.Command, _ []string) error {
	// Use central configuration service for unified configuration management
	return o.runWithCentralConfigService(ctx)
}

// runWithCentralConfigService uses the central configuration service for unified config management.
func (o *syncCloneOptions) runWithCentralConfigService(ctx context.Context) error {
	return o.runWithCentralConfigServiceUsing(ctx, o.executeProviderCloning)
}

func (o *syncCloneOptions) runWithCentralConfigServiceUsing(ctx context.Context, runner cloneTargetRunner) error {
	// 깃발 값부터 본다. 파일을 읽지도 파싱하지도 않고 판단할 수 있는 것이라
	// 제일 앞에 둔다. 예전에는 설정을 다 읽고 검사한 다음에야 확인해서,
	// gz synclone --strategy bogus가 오타 대신 설정 오류를 답했다.
	if o.strategy != "reset" && o.strategy != "pull" && o.strategy != "fetch" {
		return fmt.Errorf("invalid strategy: %s. Must be one of: reset, pull, fetch", o.strategy)
	}

	if err := ctx.Err(); err != nil {
		return fmt.Errorf("operation canceled: %w", err)
	}

	// Create configuration service
	configService, err := config.CreateDefaultConfigService()
	if err != nil {
		return fmt.Errorf("failed to create configuration service: %w", err)
	}

	// Load configuration (supports both unified and legacy formats with auto-migration)
	var configPath string
	if o.configFile != "" {
		configPath = o.configFile
	}

	_, err = configService.LoadConfiguration(ctx, configPath)
	if err != nil {
		// If no configuration file is found and no specific config file was provided,
		// show help instead of erroring out
		if configPath == "" && isConfigNotFoundError(err) {
			fmt.Println("No configuration file found. Please provide a configuration file or use one of the subcommands.")
			fmt.Println("\nAvailable subcommands:")
			fmt.Println("  github   - Clone from GitHub organizations")
			fmt.Println("  gitlab   - Clone from GitLab groups")
			fmt.Println("  gitea    - Clone from Gitea organizations")
			fmt.Println("  validate - Validate configuration file")
			fmt.Println("  state    - Manage operation state")
			fmt.Println("\nExample configuration files can be found in the examples/ directory.")
			fmt.Println("Use --help or -h for more detailed usage information.")
			return nil
		}
		return gerrors.Wrap(err, gerrors.ErrConfigNotFound)
	}

	// Show migration warnings if any
	warnings := configService.GetWarnings()
	for _, warning := range warnings {
		fmt.Printf("⚠ Warning: %s\n", warning)
	}

	// Show required actions if any
	actions := configService.GetRequiredActions()
	for _, action := range actions {
		fmt.Printf("📋 Action required: %s\n", action)
	}

	// Get bulk clone targets using the service
	targets, err := configService.GetBulkCloneTargets(ctx, o.providerFilter)
	if err != nil {
		return fmt.Errorf("failed to get bulk clone targets: %w", err)
	}

	if len(targets) == 0 {
		fmt.Println("No targets found to process")
		return nil
	}

	fmt.Printf("Found %d targets to process\n", len(targets))

	// 일부 실패 뒤에도 다른 대상은 처리하되 최종 결과에 모든 원인을 남긴다.
	var targetErrors []error
	for _, target := range targets {
		// Check for cancellation before starting each target
		select {
		case <-ctx.Done():
			return errors.Join(append(targetErrors, fmt.Errorf("operation canceled: %w", ctx.Err()))...)
		default:
		}

		fmt.Printf("Processing %s organization: %s -> %s\n", target.Provider, target.Name, target.CloneDir)

		err := runner(ctx, target, target.CloneDir)
		if err != nil {
			fmt.Printf("❌ Error processing %s/%s: %v\n", target.Provider, target.Name, err)
			targetErrors = append(targetErrors, fmt.Errorf("failed to process %s/%s: %w", target.Provider, target.Name, err))
		}
		if ctx.Err() != nil {
			return errors.Join(append(targetErrors, fmt.Errorf("operation canceled: %w", ctx.Err()))...)
		}
		if err != nil {
			continue
		}

		fmt.Printf("✅ Successfully processed %s/%s\n", target.Provider, target.Name)
	}

	return errors.Join(targetErrors...)
}

// executeProviderCloning executes the cloning operation for a specific provider.
func (o *syncCloneOptions) executeProviderCloning(ctx context.Context, target pkgconfig.BulkCloneTarget, targetPath string) error {
	switch target.Provider {
	case pkgconfig.ProviderGitHub:
		// Use resumable clone if requested or if parallel/worker pool is enabled
		if o.resume || o.parallel > 1 {
			return github.RefreshAllResumable(ctx, targetPath, target.Name, target.Strategy, o.parallel, o.maxRetries, o.resume, o.progressMode)
		}

		return github.RefreshAll(ctx, targetPath, target.Name, target.Strategy)
	case pkgconfig.ProviderGitLab:
		// Use resumable clone if requested or if parallel/worker pool is enabled
		if o.resume || o.parallel > 1 {
			return gitlab.RefreshAllResumable(ctx, targetPath, target.Name, target.Strategy, o.parallel, o.maxRetries, o.resume, o.progressMode)
		}

		return gitlab.RefreshAll(ctx, targetPath, target.Name, target.Strategy)
	case pkgconfig.ProviderGitea:
		// Gitea support would go here
		return fmt.Errorf("gitea provider not yet implemented for gzh.yaml format")
	default:
		return fmt.Errorf("unsupported provider: %s", target.Provider)
	}
}

// isConfigNotFoundError checks if the error indicates a configuration file was not found.
func isConfigNotFoundError(err error) bool {
	return errors.Is(err, gerrors.ErrConfigNotFound)
}
