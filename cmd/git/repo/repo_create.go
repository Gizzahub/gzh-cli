// Copyright (c) 2025 Gizzahub
// SPDX-License-Identifier: MIT

package repo

import (
	"context"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"

	corecli "github.com/gizzahub/gzh-cli-core/cli"
	"github.com/gizzahub/gzh-cli/pkg/git/provider"
	"github.com/gizzahub/gzh-cli/pkg/gitea"
	"github.com/gizzahub/gzh-cli/pkg/github"
	"github.com/gizzahub/gzh-cli/pkg/gitlab"
)

// CreateOptions contains options for repository creation.
type CreateOptions struct {
	// Required fields
	Provider string
	Org      string
	Name     string

	// Repository settings
	Description string
	Private     bool
	Template    string

	// Initialization options
	AutoInit          bool
	GitignoreTemplate string
	License           string
	DefaultBranch     string

	// Features
	Issues   bool
	Wiki     bool
	Projects bool

	// Advanced settings
	Homepage         string
	Topics           []string
	AllowMergeCommit bool
	AllowSquashMerge bool
	AllowRebaseMerge bool

	// Output options
	Format string
	output corecli.OutputOptions
	writer io.Writer
	Quiet  bool
}

// newRepoCreateCmd creates the repo create command.
func newRepoCreateCmd() *cobra.Command {
	opts := &CreateOptions{
		AutoInit:         true,
		DefaultBranch:    "main",
		Issues:           true,
		AllowMergeCommit: true,
		AllowSquashMerge: true,
		AllowRebaseMerge: true,
		Format:           "table",
	}

	var output corecli.OutputV2Flags
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a new repository",
		Long: `Create a new repository on the specified Git platform with
customizable settings including visibility, templates, and initialization options.

This command provides comprehensive repository creation capabilities including:
- Template-based repository creation
- Advanced repository settings and permissions
- Automatic initialization with README, gitignore, and license
- Support for all major Git platforms`,
		Example: `  # Create a public repository
  gz git repo create --provider github --org myorg --name newrepo

  # Create from template
  gz git repo create --provider github --template myorg/template-repo --name myapp

  # Create with full options
  gz git repo create --provider gitlab --org mygroup --name api \
    --private --description "API service" --auto-init --license MIT

  # Create with topics and homepage
  gz git repo create --provider github --org myorg --name webapp \
    --description "Web application" --homepage "https://example.com" \
    --topics "javascript,react,webapp"`,
		RunE: func(cmd *cobra.Command, args []string) error {
			options, err := output.Resolve()
			if err != nil {
				return err
			}
			opts.output, opts.writer = options, cmd.OutOrStdout()
			opts.Format = options.Format
			if opts.Format == "text" {
				opts.Format = "table"
			}
			return runRepoCreate(cmd.Context(), opts)
		},
	}

	// Required flags
	cmd.Flags().StringVar(&opts.Provider, "provider", "", "Git provider (github, gitlab, gitea, gogs)")
	cmd.Flags().StringVar(&opts.Org, "org", "", "Organization/Group name")
	cmd.Flags().StringVar(&opts.Name, "name", "", "Repository name")

	// Repository settings
	cmd.Flags().StringVar(&opts.Description, "description", "", "Repository description")
	cmd.Flags().BoolVar(&opts.Private, "private", false, "Create as private repository")
	cmd.Flags().StringVar(&opts.Template, "template", "", "Template repository (org/repo)")

	// Initialization options
	cmd.Flags().BoolVar(&opts.AutoInit, "auto-init", true, "Initialize with README")
	cmd.Flags().StringVar(&opts.GitignoreTemplate, "gitignore", "", "Gitignore template name")
	cmd.Flags().StringVar(&opts.License, "license", "", "License template (MIT, Apache-2.0, GPL-3.0, etc.)")
	cmd.Flags().StringVar(&opts.DefaultBranch, "default-branch", "main", "Default branch name")

	// Features
	cmd.Flags().BoolVar(&opts.Issues, "issues", true, "Enable issues")
	cmd.Flags().BoolVar(&opts.Wiki, "wiki", false, "Enable wiki")
	cmd.Flags().BoolVar(&opts.Projects, "projects", false, "Enable projects")

	// Advanced settings
	cmd.Flags().StringVar(&opts.Homepage, "homepage", "", "Repository homepage URL")
	cmd.Flags().StringSliceVar(&opts.Topics, "topics", nil, "Repository topics/tags")
	cmd.Flags().BoolVar(&opts.AllowMergeCommit, "allow-merge-commit", true, "Allow merge commits")
	cmd.Flags().BoolVar(&opts.AllowSquashMerge, "allow-squash-merge", true, "Allow squash merging")
	cmd.Flags().BoolVar(&opts.AllowRebaseMerge, "allow-rebase-merge", true, "Allow rebase merging")

	// Output options
	corecli.AddOutputV2Flags(cmd, &output)
	cmd.Flags().BoolVar(&opts.Quiet, "no-confirmation-message", false, "Suppress human-readable confirmation")

	// Mark required flags
	cmd.MarkFlagRequired("provider")
	cmd.MarkFlagRequired("org")
	cmd.MarkFlagRequired("name")

	return cmd
}

// runRepoCreate executes the repository creation operation.
func runRepoCreate(ctx context.Context, opts *CreateOptions) error {
	// Validate options
	if err := opts.Validate(); err != nil {
		return fmt.Errorf("invalid options: %w", err)
	}

	// Get provider
	gitProvider, err := getGitProvider(opts.Provider, opts.Org)
	if err != nil {
		return fmt.Errorf("failed to get provider: %w", err)
	}

	// Create repository request
	request := opts.toCreateRequest()

	// Execute creation
	repo, err := gitProvider.CreateRepository(ctx, request)
	if err != nil {
		return fmt.Errorf("failed to create repository: %w", err)
	}

	// Output result
	if opts.Format == "table" {
		if opts.Quiet {
			return nil
		}
		return outputRepositoryTable(repo)
	}
	options := opts.output
	options.Format = opts.Format
	out := corecli.NewOutput().SetOptions(options)
	if opts.writer != nil {
		out.SetWriter(opts.writer)
	}
	return out.Print(repo)
}

// Validate validates the create options.
func (opts *CreateOptions) Validate() error {
	if opts.Provider == "" {
		return fmt.Errorf("provider is required")
	}

	if opts.Org == "" {
		return fmt.Errorf("organization is required")
	}

	if opts.Name == "" {
		return fmt.Errorf("repository name is required")
	}

	// Validate repository name
	if err := validateRepositoryName(opts.Name); err != nil {
		return fmt.Errorf("invalid repository name: %w", err)
	}

	// Validate template format if provided
	if opts.Template != "" {
		if !strings.Contains(opts.Template, "/") {
			return fmt.Errorf("template must be in format 'owner/repo'")
		}
	}

	// Validate output format
	if !isValidOutputFormat(opts.Format) {
		return fmt.Errorf("invalid output format: %s (valid: table, json, yaml)", opts.Format)
	}

	return nil
}

// toCreateRequest converts CreateOptions to provider.CreateRepoRequest.
func (opts *CreateOptions) toCreateRequest() provider.CreateRepoRequest {
	// Parse template if provided
	var templateOwner, templateRepo string
	if opts.Template != "" {
		parts := strings.SplitN(opts.Template, "/", 2)
		if len(parts) == 2 {
			templateOwner = parts[0]
			templateRepo = parts[1]
		}
	}

	// Determine visibility
	visibility := provider.VisibilityPublic
	if opts.Private {
		visibility = provider.VisibilityPrivate
	}

	return provider.CreateRepoRequest{
		Owner:             opts.Org,
		Name:              opts.Name,
		Description:       opts.Description,
		Homepage:          opts.Homepage,
		Private:           opts.Private,
		Visibility:        visibility,
		HasIssues:         opts.Issues,
		HasProjects:       opts.Projects,
		HasWiki:           opts.Wiki,
		AutoInit:          opts.AutoInit,
		GitignoreTemplate: opts.GitignoreTemplate,
		LicenseTemplate:   opts.License,
		AllowSquashMerge:  opts.AllowSquashMerge,
		AllowMergeCommit:  opts.AllowMergeCommit,
		AllowRebaseMerge:  opts.AllowRebaseMerge,
		DefaultBranch:     opts.DefaultBranch,
		Topics:            opts.Topics,
		TemplateOwner:     templateOwner,
		TemplateRepo:      templateRepo,
	}
}

// validateRepositoryName validates repository name according to Git hosting standards.
func validateRepositoryName(name string) error {
	if len(name) == 0 {
		return fmt.Errorf("name cannot be empty")
	}

	if len(name) > 100 {
		return fmt.Errorf("name too long (max 100 characters)")
	}

	// Check for invalid characters
	for _, char := range name {
		if !isValidRepoNameChar(char) {
			return fmt.Errorf("invalid character '%c' in repository name", char)
		}
	}

	// Check for reserved names
	if isReservedName(name) {
		return fmt.Errorf("'%s' is a reserved name", name)
	}

	return nil
}

// isValidRepoNameChar checks if a character is valid in repository names.
func isValidRepoNameChar(r rune) bool {
	return (r >= 'a' && r <= 'z') ||
		(r >= 'A' && r <= 'Z') ||
		(r >= '0' && r <= '9') ||
		r == '-' || r == '_' || r == '.'
}

// isReservedName checks if a name is reserved.
func isReservedName(name string) bool {
	reserved := []string{
		"admin", "api", "app", "blog", "docs", "help", "mail", "support",
		"www", "ftp", "ssh", "git", "raw", "gist", "status", "wiki",
	}

	lower := strings.ToLower(name)
	return slices.Contains(reserved, lower)
}

// isValidOutputFormat checks if the output format is valid.
func isValidOutputFormat(format string) bool {
	validFormats := []string{"table", "json", "yaml"}
	return slices.Contains(validFormats, format)
}

// getGitProvider resolves a provider instance for the specified type and
// organization. Every repo command except clone reaches its provider through
// here, so this is the seam tests substitute a double at; clone has its own
// (getCloneProvider) because it sources credentials from flags instead.
var getGitProvider = newGitProvider

// newGitProvider builds a real provider from the registered constructors.
func newGitProvider(providerType, org string) (provider.GitProvider, error) {
	// Create and configure provider factory
	factory := provider.NewProviderFactory()

	// Register all available providers
	if err := registerProviders(factory); err != nil {
		return nil, fmt.Errorf("failed to register providers: %w", err)
	}

	// Create provider configuration based on type
	config, err := createProviderConfig(providerType, org)
	if err != nil {
		return nil, fmt.Errorf("failed to create provider config: %w", err)
	}

	// Create provider instance
	gitProvider, err := factory.CreateProviderByType(providerType, config)
	if err != nil {
		return nil, fmt.Errorf("failed to create %s provider: %w", providerType, err)
	}

	return gitProvider, nil
}

// registerProviders registers all available provider constructors.
func registerProviders(factory *provider.ProviderFactory) error {
	constructors := []struct {
		name string
		ctor provider.ProviderConstructor
	}{
		{"github", github.CreateGitHubProvider},
		{"gitlab", gitlab.CreateGitLabProvider},
		{"gitea", gitea.CreateGiteaProvider},
	}

	for _, c := range constructors {
		if err := factory.RegisterProvider(c.name, c.ctor); err != nil {
			return fmt.Errorf("failed to register %s provider: %w", c.name, err)
		}
	}

	return nil
}

// createProviderConfig creates a provider configuration for the given type and org
func createProviderConfig(providerType, org string) (*provider.ProviderConfig, error) {
	config := &provider.ProviderConfig{
		Type:    providerType,
		Name:    fmt.Sprintf("%s-%s", providerType, org),
		Enabled: true,
	}

	// Set provider-specific defaults
	switch providerType {
	case "github":
		config.BaseURL = "https://api.github.com"
		config.Token = getTokenFromEnv("GITHUB_TOKEN")
	case "gitlab":
		config.BaseURL = "https://gitlab.com/api/v4"
		config.Token = getTokenFromEnv("GITLAB_TOKEN")
	case "gitea":
		config.BaseURL = "https://gitea.com/api/v1"
		config.Token = getTokenFromEnv("GITEA_TOKEN")
	default:
		return nil, fmt.Errorf("unsupported provider type: %s", providerType)
	}

	if config.Token == "" {
		return nil, fmt.Errorf("authentication token required for %s (set %s_TOKEN environment variable)",
			providerType, strings.ToUpper(providerType))
	}

	return config, nil
}

// getTokenFromEnv gets authentication token from environment variable
func getTokenFromEnv(envVar string) string {
	token := os.Getenv(envVar)
	if token == "" {
		// Also try common alternative naming patterns
		switch envVar {
		case "GITHUB_TOKEN":
			if alt := os.Getenv("GH_TOKEN"); alt != "" {
				return alt
			}
		case "GITLAB_TOKEN":
			if alt := os.Getenv("GL_TOKEN"); alt != "" {
				return alt
			}
		}
	}
	return token
}

// outputRepository outputs repository information in the specified format.
func outputRepositoryTable(repo *provider.Repository) error {
	fmt.Printf("\n✅ Repository created successfully!\n\n")
	fmt.Printf("Name:         %s\n", repo.FullName)
	fmt.Printf("Description:  %s\n", repo.Description)
	fmt.Printf("Private:      %v\n", repo.Private)
	fmt.Printf("URL:          %s\n", repo.HTMLURL)
	fmt.Printf("Clone URL:    %s\n", repo.CloneURL)
	fmt.Printf("SSH URL:      %s\n", repo.SSHURL)
	fmt.Printf("Created:      %s\n", repo.CreatedAt.Format(time.RFC3339))

	if len(repo.Topics) > 0 {
		fmt.Printf("Topics:       %s\n", strings.Join(repo.Topics, ", "))
	}

	return nil
}

// outputRepositoryJSON outputs repository in JSON format.
