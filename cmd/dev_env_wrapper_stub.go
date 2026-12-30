// Copyright (c) 2025 Gizzahub
// SPDX-License-Identifier: MIT

//go:build !devenv_external

package cmd

import (
	devenv "github.com/gizzahub/gzh-cli/cmd/dev-env"
	"github.com/gizzahub/gzh-cli/internal/app"
)

// RegisterDevEnvCmd는 기본 빌드에서 내부 명령을 등록한다.
func RegisterDevEnvCmd(appCtx *app.AppContext) {
	devenv.RegisterDevEnvCmd(appCtx)
}

// NOTE: When devenv_external build tag is NOT set, the dev-env command
// is registered via the cmd/dev-env package (see root.go).
//
// The external wrapper (dev_env_wrapper.go) is available for future migration
// when all dev-env subcommands are moved to the gzh-cli-dev-env library.
//
// To test the external wrapper, build with: go build -tags devenv_external
//
// Current status:
// - Library provides: status, tui, switch-all commands
// - Old package provides: kubeconfig, docker, aws, gcloud, azure, ssh commands
//
// Migration plan:
// 1. Move remaining subcommands to gzh-cli-dev-env library
// 2. Enable devenv_external build tag
// 3. Remove cmd/dev-env package
