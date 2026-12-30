// Copyright (c) 2026 Gizzahub
// SPDX-License-Identifier: MIT

package gitsync

import (
	"bytes"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"

	corecli "github.com/gizzahub/gzh-cli-core/cli"
)

// 레거시 팩토리의 요청 옵션을 유지하고 결과 문서에서 안내를 분리한다.
func TestEmbeddedOutputPolicy(t *testing.T) {
	root := NewGitSyncCmd(nil)
	require.NoError(t, corecli.ValidateOutputTree(root))
	generate, _, err := root.Find([]string{"config", "generate"})
	require.NoError(t, err)
	require.NoError(t, generate.ParseFlags([]string{"--output-file", "sync.yaml", "--all-fields"}))
	require.Nil(t, generate.Flags().Lookup("output"))
	require.Nil(t, generate.Flags().Lookup("full"))
	require.NotNil(t, generate.Flags().Lookup("org"))
}

func TestStatusDocument(t *testing.T) {
	var out, diagnostics bytes.Buffer
	cmd := &cobra.Command{}
	cmd.SetErr(&diagnostics)
	options := corecli.OutputOptions{Format: "json", Compact: true}
	data := []byte("Using config: fixture.yaml\n✓ Snapshot saved to history\n{\"results\": [], \"total_duration_ms\": 0.5}\n")
	require.NoError(t, printStatus(cmd, &out, options, data))
	require.Equal(t, "{\"results\":[],\"total_duration_ms\":0.5}\n", out.String())
	require.Equal(t, "Using config: fixture.yaml\n✓ Snapshot saved to history\n", diagnostics.String())

	out.Reset()
	require.NoError(t, printStatus(cmd, &out, options, []byte("No repositories found\n")))
	require.JSONEq(t, `{"results":[],"summary":{}}`, out.String())
	out.Reset()
	require.Error(t, printStatus(cmd, &out, options, []byte("notice\n{}")))
	require.Empty(t, out.String())
}
