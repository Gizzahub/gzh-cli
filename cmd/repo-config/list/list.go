// Copyright (c) 2025 Gizzahub
// SPDX-License-Identifier: MIT

package list

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/gizzahub/gzh-cli/internal/cli"
	"github.com/gizzahub/gzh-cli/internal/services"
)

// GlobalFlags represents global flags for all repo-config commands.
type GlobalFlags struct {
	Organization string
	ConfigFile   string
	Token        string
	DryRun       bool
	Verbose      bool
	Parallel     int
	Timeout      string
}

// NewCmd creates the list subcommand.
func NewCmd() *cobra.Command {
	var (
		flags      GlobalFlags
		showConfig bool
	)

	builder := cli.NewCommandBuilder("list", "List repositories with current configuration").
		WithLongDescription(`List repositories in the organization with their current configuration status.

This command shows repository details including:
- Basic information (name, description, visibility)
- Current configuration status
- Template assignment (compliance and issue counts are not assessed)
- Security settings summary

Output formats:
- text: Human-readable table format
- json: JSON format for programmatic use
- yaml: YAML format for configuration export

Examples:
  gz repo-config list --org myorg                    # List all repositories
  gz repo-config list --filter "^api-.*"            # Filter by name pattern
  gz repo-config list --format json                 # JSON output
  gz repo-config list --show-config                 # Include configuration details
  gz repo-config list --limit 50                    # Limit results`).
		WithOrganizationFlag(true).
		WithTokenFlag().
		WithConfigFileFlag().
		WithDocumentOutput().
		WithFilterFlag().
		WithLimitFlag(0).
		WithCustomBoolFlag("show-config", false, "Include detailed configuration", &showConfig).
		WithRunFuncE(func(ctx context.Context, commonFlags *cli.CommonFlags, args []string) error {
			// Map common flags to GlobalFlags
			flags.Organization = commonFlags.Organization
			flags.Token = commonFlags.Token
			flags.ConfigFile = commonFlags.ConfigFile
			flags.Verbose = commonFlags.Verbose

			return runListCommand(ctx, flags, commonFlags.Filter, commonFlags, showConfig, commonFlags.Limit)
		})

	return builder.Build()
}

// runListCommand executes the list command.
func runListCommand(ctx context.Context, flags GlobalFlags, filter string, output *cli.CommonFlags, showConfig bool, limit int) error {
	format := output.Format
	if flags.Organization == "" {
		return fmt.Errorf("organization is required (use --org flag)")
	}

	// Display header
	if format == "table" {
		displayListHeader(flags.Organization)
	}

	// Create service and prepare options
	service := services.NewRepoConfigService()
	opts := services.ListOptions{
		Organization: flags.Organization,
		Filter:       filter,
		Format:       format,
		ShowConfig:   showConfig,
		Limit:        limit,
		Token:        flags.Token,
		ConfigFile:   flags.ConfigFile,
		Verbose:      flags.Verbose,
	}

	// Get repository list from service
	repositories, err := service.ListRepositories(ctx, opts)
	if err != nil {
		return fmt.Errorf("failed to list repositories: %w", err)
	}

	// Display results
	if format == "json" || format == "yaml" {
		return output.PrintDocument(repositories)
	}
	return displayRepositoryList(repositories, format, showConfig)
}

// displayListHeader displays the list command header.
func displayListHeader(organization string) {
	fmt.Printf("📋 Repository Configuration Status for %s\n", organization)
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Println()
}

// printTableFormat prints repositories in table format.
func printTableFormat(repos []services.RepositoryInfo, showConfig bool) {
	fmt.Printf("%-20s %-12s %-12s %-10s %s\n", "NAME", "VISIBILITY", "TEMPLATE", "COMPLIANT", "ISSUES")
	fmt.Println("────────────────────────────────────────────────────────────────────")

	for _, repo := range repos {
		// 현재 listing은 감사를 수행하지 않으므로 legacy bool/0을 판정으로 출력하지 않는다.
		compliantSymbol := "NOT_ASSESSED"
		issuesStr := "NOT_ASSESSED"

		fmt.Printf(
			"%-20s %-12s %-12s %-10s %s\n",
			repo.Name,
			repo.Visibility,
			repo.Template,
			compliantSymbol,
			issuesStr,
		)

		if showConfig {
			fmt.Printf("  Description: %s\n", repo.Description)
			fmt.Println()
		}
	}

	fmt.Println()
	fmt.Printf("Total repositories: %d\n", len(repos))

	fmt.Printf("Compliance: not assessed (%d repositories)\n", len(repos))
}

// displayRepositoryList displays the repository list in the specified format.
func displayRepositoryList(repositories []services.RepositoryInfo, format string, showConfig bool) error {
	formatter := cli.NewOutputFormatter(format)

	switch format {
	case "table":
		printTableFormat(repositories, showConfig)
	case "json", "yaml":
		return formatter.FormatOutput(repositories)
	default:
		return fmt.Errorf("unsupported format: %s", format)
	}

	return nil
}
