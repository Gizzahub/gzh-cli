// Copyright (c) 2026 Gizzahub
// SPDX-License-Identifier: MIT

package synclone

import (
	"github.com/spf13/cobra"

	corecli "github.com/gizzahub/gzh-cli-core/cli"
	"github.com/gizzahub/gzh-cli/internal/app"
)

// newSyncCloneConfigCmd creates the config subcommand for synclone.
func newSyncCloneConfigCmd(appCtx *app.AppContext) *cobra.Command {
	_ = appCtx
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Manage synclone configuration files",
		Long: `Manage synclone configuration files including generation, validation, and conversion.

This command provides tools for working with synclone configuration files:
- Generate configurations from existing repositories
- Validate configuration syntax and structure
- Convert between configuration formats`,
	}

	// Add subcommands
	cmd.AddCommand(newConfigGenerateCmd())
	cmd.AddCommand(newConfigValidateCmd())
	cmd.AddCommand(newConfigConvertCmd())

	corecli.DeclareTextOutput(cmd)
	return cmd
}
