// Copyright (c) 2025 Gizzahub
// SPDX-License-Identifier: MIT

package version

import (
	"fmt"

	"github.com/spf13/cobra"

	corecli "github.com/gizzahub/gzh-cli-core/cli"
)

// NewVersionCmd 버전 커맨드 생성.
func NewVersionCmd(version string) *cobra.Command {
	var output corecli.OutputV2Flags
	cmd := &cobra.Command{
		Use:          "version",
		Short:        "gz version information",
		Args:         cobra.NoArgs,
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if version == "" {
				version = "dev"
			}
			options, err := output.Resolve()
			if err != nil {
				return err
			}
			if options.Format == "text" {
				_, err := fmt.Fprintf(cmd.OutOrStdout(), "gz version %s\n", version)
				return err
			}
			return corecli.NewOutput().SetWriter(cmd.OutOrStdout()).SetOptions(options).Print(map[string]string{"version": version})
		},
	}
	corecli.AddOutputV2Flags(cmd, &output)
	return cmd
}
