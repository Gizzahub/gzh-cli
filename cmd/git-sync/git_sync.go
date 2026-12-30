package gitsync

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"gopkg.in/yaml.v3"

	corecli "github.com/gizzahub/gzh-cli-core/cli"
	"github.com/gizzahub/gzh-cli-gitforge/pkg/reposync"
	"github.com/gizzahub/gzh-cli-gitforge/pkg/reposynccli"
	"github.com/gizzahub/gzh-cli/internal/app"
)

// NewGitSyncCmd는 `gz git-sync` 커맨드를 생성합니다.
func NewGitSyncCmd(_ *app.AppContext) *cobra.Command {
	planner := reposync.FSPlanner{}
	executor := reposync.GitExecutor{}
	state := reposync.NewInMemoryStateStore()
	orchestrator := reposync.NewOrchestrator(planner, executor, state)

	factory := reposynccli.CommandFactory{
		Use:          "git-sync",
		Short:        "Git repository synchronization",
		Orchestrator: orchestrator,
		SpecLoader:   reposynccli.FileSpecLoader{},
	}

	root := factory.NewRootCmd()
	// v0.15.0의 공개 팩토리가 제공하는 명령만 명시적으로 등록한다.
	// 새 명령이나 예약 플래그가 추가되면 상위 트리 검증에서 실패한다.
	root.Long = strings.ReplaceAll(root.Long, "gz-git forge", "gz git-sync")
	root.Long = strings.ReplaceAll(root.Long, " -o ", " --output-file ")
	corecli.DeclareTextOutput(root)
	for _, child := range root.Commands() {
		switch child.Name() {
		case "from", "setup":
			corecli.DeclareTextOutput(child)
		case "config":
			corecli.DeclareTextOutput(child)
			for _, generate := range child.Commands() {
				if generate.Name() == "generate" {
					adaptGenerate(generate)
				}
			}
		case "status":
			adaptStatus(child)
		}
	}
	return root
}

// 기존 라이브러리의 옵션 바인딩, 필수 플래그와 실행기를 유지한다.
func adaptGenerate(cmd *cobra.Command) {
	flags := cmd.Flags()
	cmd.ResetFlags()
	flags.VisitAll(func(flag *pflag.Flag) {
		switch flag.Name {
		case "output":
			flag.Name, flag.Shorthand = "output-file", ""
		case "full":
			flag.Name = "all-fields"
		}
		cmd.Flags().AddFlag(flag)
	})
	cmd.Long = strings.ReplaceAll(cmd.Long, "gz-git forge", "gz git-sync")
	cmd.Long = strings.ReplaceAll(cmd.Long, " -o ", " --output-file ")
	corecli.DeclareTextOutput(cmd)
}

// 상태 조회는 라이브러리가 만든 보고서의 필드를 유지한다.
func adaptStatus(cmd *cobra.Command) {
	flags := cmd.Flags()
	legacyFormat := flags.Lookup("format")
	cmd.ResetFlags()
	flags.VisitAll(func(flag *pflag.Flag) {
		switch flag.Name {
		case "format":
			return
		case "verbose":
			flag.Name, flag.Shorthand = "details", ""
		}
		cmd.Flags().AddFlag(flag)
	})
	cmd.Long = strings.ReplaceAll(cmd.Long, "gz-git forge", "gz git-sync")
	cmd.Long = strings.ReplaceAll(cmd.Long, "--verbose", "--details")
	cmd.Long += "\nUse --output text for interactive --tui."
	var output corecli.OutputV2Flags
	corecli.AddOutputV2Flags(cmd, &output)
	run := cmd.RunE
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		options, err := output.Resolve()
		if err != nil {
			return err
		}
		if options.Format == "text" {
			if err := legacyFormat.Value.Set("default"); err != nil {
				return err
			}
			return run(cmd, args)
		}
		if interactive, _ := cmd.Flags().GetBool("tui"); interactive {
			return fmt.Errorf("--tui requires --output text")
		}
		if err := legacyFormat.Value.Set("json"); err != nil {
			return err
		}
		var buffer bytes.Buffer
		writer := cmd.OutOrStdout()
		cmd.SetOut(&buffer)
		defer cmd.SetOut(writer)
		if err := run(cmd, args); err != nil {
			return err
		}
		return printStatus(cmd, writer, options, buffer.Bytes())
	}
}

// v0.15.0은 자동 설정 선택과 스냅샷 저장 안내를 보고서 앞에 출력한다.
func printStatus(cmd *cobra.Command, writer io.Writer, options corecli.OutputOptions, data []byte) error {
	for bytes.HasPrefix(data, []byte("Using config: ")) || bytes.HasPrefix(data, []byte("✓ Snapshot saved to ")) {
		line, rest, found := bytes.Cut(data, []byte("\n"))
		if !found {
			return fmt.Errorf("incomplete git-sync status diagnostics")
		}
		if _, err := fmt.Fprintln(cmd.ErrOrStderr(), string(line)); err != nil {
			return err
		}
		data = rest
	}
	data = bytes.TrimSpace(data)
	if bytes.Equal(data, []byte("No repositories found")) {
		data = []byte(`{"results":[],"summary":{}}`)
	}
	if !json.Valid(data) {
		return fmt.Errorf("invalid git-sync status document")
	}
	out := corecli.NewOutput().SetWriter(writer).SetOptions(options)
	if options.Format == "yaml" {
		var node yaml.Node
		if err := yaml.Unmarshal(data, &node); err != nil {
			return err
		}
		return out.Print(&node)
	}
	return out.Print(json.RawMessage(data))
}
