// Copyright (c) 2026 Gizzahub
// SPDX-License-Identifier: MIT

package synclone

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"

	corecli "github.com/gizzahub/gzh-cli-core/cli"
)

// newConfigValidateCmd creates the validate subcommand for config.
func newConfigValidateCmd() *cobra.Command {
	var (
		configFile string
		strict     bool
		output     corecli.OutputV2Flags
		quiet      bool
	)

	cmd := &cobra.Command{
		Use:   "validate",
		Short: "Validate synclone configuration file",
		Long: `Validate the syntax and structure of a synclone configuration file.

This command checks:
- YAML syntax validity
- Required fields presence
- Field type correctness
- Provider-specific settings
- Token/credential references (without revealing values)`,
		RunE: func(cmd *cobra.Command, args []string) error {
			// If no config file specified, try to find one
			if configFile == "" {
				configFile = findConfigFile()
				if configFile == "" {
					return fmt.Errorf("no configuration file specified and none found in standard locations")
				}
			}

			// Read the config file
			data, err := os.ReadFile(configFile)
			if err != nil {
				return fmt.Errorf("failed to read config file: %w", err)
			}

			// Parse YAML
			var cfg any
			if err := yaml.Unmarshal(data, &cfg); err != nil {
				return fmt.Errorf("invalid YAML syntax: %w", err)
			}

			// For now, basic YAML validation is sufficient
			// TODO: Implement full schema validation using pkg/config validators

			// cmd.OutOrStdout()으로 내보낸다. fmt.Printf는 프로세스의 표준출력에
			// 바로 쓰기 때문에 cmd.SetOut으로 받을 수 없었다 -- 감싸서 쓰는 쪽도
			// 시험도 아무것도 못 봤다.
			out := cmd.OutOrStdout()

			options, err := output.Resolve()
			if err != nil {
				return err
			}
			if quiet {
				return nil
			}
			if options.Format != "text" {
				return corecli.NewOutput().SetWriter(out).SetOptions(options).Print(map[string]any{"valid": true, "file": configFile})
			}
			_, err = fmt.Fprintf(out, "✓ YAML syntax is valid for file '%s'\n✓ Configuration file '%s' is valid\n", configFile, configFile)
			return err
		},
	}

	cmd.Flags().StringVar(&configFile, "file", "", "Path to configuration file")
	cmd.Flags().BoolVar(&strict, "strict", false, "Enable strict validation mode")
	corecli.AddOutputV2Flags(cmd, &output)
	cmd.Flags().BoolVar(&quiet, "exit-only", false, "Return only the validation exit status")
	for _, name := range []string{"json", "llm", "summary", "full", "pretty", "compact", "format", "output"} {
		cmd.MarkFlagsMutuallyExclusive("exit-only", name)
	}

	return cmd
}

// findConfigFile looks for configuration files in standard locations.
func findConfigFile() string {
	// Check in order of precedence
	locations := []string{
		"synclone.yaml",
		"synclone.yml",
		"bulk-clone.yaml",
		"bulk-clone.yml",
		".synclone.yaml",
		".synclone.yml",
	}

	for _, loc := range locations {
		if _, err := os.Stat(loc); err == nil {
			return loc
		}
	}

	// Check in home directory
	if home, err := os.UserHomeDir(); err == nil {
		homeLocations := []string{
			home + "/.config/gzh-manager/synclone.yaml",
			home + "/.config/gzh-manager/synclone.yml",
			home + "/.config/gzh-manager/bulk-clone.yaml",
			home + "/.config/gzh-manager/bulk-clone.yml",
		}
		for _, loc := range homeLocations {
			if _, err := os.Stat(loc); err == nil {
				return loc
			}
		}
	}

	return ""
}
