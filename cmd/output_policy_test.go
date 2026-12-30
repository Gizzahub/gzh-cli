// Copyright (c) 2026 Gizzahub
// SPDX-License-Identifier: MIT

package cmd

import (
	"context"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"

	corecli "github.com/gizzahub/gzh-cli-core/cli"
	"github.com/gizzahub/gzh-cli/internal/app"
)

// 실제 등록 경로에서 기본 명령, 라이브러리 래퍼와 숨은 명령을 함께 검사한다.
func TestOutputPolicyTree(t *testing.T) {
	t.Setenv("GZH_DEBUG_SHELL", "1")
	root := NewRootCmdForGeneration(context.Background(), "dev", app.NewTestAppContext())
	require.NoError(t, corecli.ValidateOutputTree(root))
	for _, name := range []string{"version", "doctor", "shell", "git-sync", "quality", "shellforge", "net-env"} {
		require.NotNil(t, findCommand(root, name), name)
	}

	// 새 명령이 숨겨져 있어도 정책 누락을 놓치지 않는다.
	root.AddCommand(&cobra.Command{Use: "missing", Hidden: true, Aliases: []string{"unlisted"}})
	require.ErrorContains(t, corecli.ValidateOutputTree(root), "gz missing: missing output policy")
}
