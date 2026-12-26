// ---
// relationships:
//
//	references: [README, overview, install, usage, configuration, library]
//
// ---
package cli

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

// foreignFlags are flags the documentation names for other tools: the
// upstream CLI, docker build options, and docker run vocabulary that runArgs accepts.
var foreignFlags = map[string]bool{
	"--add-host": true, "--attach": true, "--blkio-weight": true, "--blkio-weight-device": true,
	"--cap-add": true, "--cgroup-parent": true, "--cidfile": true, "--cpu-count": true,
	"--cpu-percent": true, "--cpu-period": true, "--cpu-quota": true, "--cpu-rt-period": true,
	"--cpu-rt-runtime": true, "--cpu-shares": true, "--cpus": true, "--detach": true,
	"--device-read-bps": true, "--device-read-iops": true, "--device-write-bps": true, "--device-write-iops": true,
	"--docker-path": true, "--entrypoint": true, "--env-file": true, "--health-cmd": true,
	"--health-interval": true, "--health-retries": true, "--health-start-interval": true, "--health-start-period": true,
	"--health-timeout": true, "--init": true, "--io-maxbandwidth": true, "--io-maxiops": true, "--ip": true,
	"--ip6": true, "--kernel-memory": true, "--label-file": true, "--link-local-ip": true,
	"--log-driver": true, "--log-opt": true, "--memory-swappiness": true, "--name": true,
	"--network": true, "--no-healthcheck": true, "--oom-kill-disable": true, "--oom-score-adj": true,
	"--pids-limit": true, "--relative-paths": true, "--rm": true, "--secret": true,
	"--shm-size": true, "--ssh": true, "--storage-opt": true, "--target": true,
	"--ulimit": true, "--umask": true,
}

var (
	inlineCode = regexp.MustCompile("`([^`\n]+)`")
	flagSpan   = regexp.MustCompile(`^--[a-zA-Z][a-zA-Z-]*`)
	envPrefix  = regexp.MustCompile(`^[A-Z_][A-Z0-9_]*=\S*$`)
)

// TestDocumentedCommandsExist checks that every dcbuild command line and every
// flag the public documentation names exists in the command tree.
func TestDocumentedCommandsExist(t *testing.T) {
	root := (&application{}).command()
	initHelp(root)

	files, err := filepath.Glob("../../docs/user/*.md")
	if err != nil {
		t.Fatal(err)
	}
	files = append(files, "../../README.md")
	commands, flags := 0, 0
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		lines, spans := documentedText(string(data))
		for _, line := range lines {
			if words := commandWords(line); words != nil {
				commands++
				for _, problem := range checkCommand(root, words) {
					t.Errorf("%s: %q: %s", file, line, problem)
				}
			}
		}
		for _, span := range spans {
			flag := flagSpan.FindString(span)
			if flag == "" || foreignFlags[flag] {
				continue
			}
			flags++
			if !hasFlag(root, strings.TrimPrefix(flag, "--")) {
				t.Errorf("%s: flag %s is not a dcbuild flag", file, flag)
			}
		}
	}
	t.Logf("checked %d command lines and %d inline flags", commands, flags)
	if commands < 25 || flags < 25 {
		t.Fatalf("checked %d command lines and %d inline flags; the extraction is broken", commands, flags)
	}
}

// TestResultLineRuleAgrees holds the exceptions to "one JSON result line" and
// the exempt command list the same in every public statement of the rule.
func TestResultLineRuleAgrees(t *testing.T) {
	const prose = "except help, a valid `exec` invocation, and archive exports to stdout"
	const proseExempt = "other than `outdated`, `upgrade`, `features info`, `features resolve-dependencies`, `features test`, `features publish`, `templates metadata`, and `templates generate-docs`"
	const manifest = "except help, a valid exec and archive exports to stdout,"
	const manifestExempt = "other than outdated, upgrade, features info, features resolve-dependencies, features test, features publish, templates metadata, and templates generate-docs"
	for _, tc := range []struct {
		file, want, exempt string
		count              int
	}{
		{"../../README.md", prose, proseExempt, 1},
		{"../../docs/user/overview.md", prose, proseExempt, 2}, // the list and the comparison table
		{"../../docs/user/command-line.md", prose, proseExempt, 1},
		{"../../docs/user/docs.yml", manifest, manifestExempt, 2}, // the blurb and the highlight
	} {
		data, err := os.ReadFile(tc.file)
		if err != nil {
			t.Fatal(err)
		}
		text := strings.Join(strings.Fields(string(data)), " ")
		if got := strings.Count(text, tc.want); got != tc.count {
			t.Errorf("%s states the result-line exceptions %d times as %q, want %d", tc.file, got, tc.want, tc.count)
		}
		if got := strings.Count(text, tc.exempt); got != tc.count {
			t.Errorf("%s states the exempt command list %d times as %q, want %d", tc.file, got, tc.exempt, tc.count)
		}
	}
}

func TestCheckCommand(t *testing.T) {
	root := (&application{}).command()
	initHelp(root)
	for _, tc := range []struct {
		line string
		ok   bool
	}{
		{"dcbuild up --log-level debug --workspace-folder .", true},
		{"dcbuild up --allow-project-conflict --workspace-folder .", true},
		{"dcbuild exec --workspace-folder . -- ls --all", true},
		{"dcbuild skills install --dir .agents/skills", true},
		{"dcbuild build --load=false", true},
		{"dcbuild up --push", false},
		{"dcbuild up --rm", false},
		{"dcbuild up --health-cmd value", false},
		{"dcbuild up --health-interval 1s", false},
		{"dcbuild up --health-timeout 1s", false},
		{"dcbuild up --health-start-period 1s", false},
		{"dcbuild up --health-start-interval 1s", false},
		{"dcbuild up --health-retries 2", false},
		{"dcbuild up --no-healthcheck", false},
		{"dcbuild up --log-driver none", false},
		{"dcbuild up --cpu-period 100000", false},
		{"dcbuild up --memory-swappiness 50", false},
		{"dcbuild up --blkio-weight 500", false},
		{"dcbuild up --storage-opt size=1G", false},
		{"dcbuild up --ip 192.0.2.2", false},
		{"dcbuild up --ip6 2001:db8::2", false},
		{"dcbuild up --link-local-ip 169.254.1.2", false},
		{"dcbuild up --cpu-count 1", false},
		{"dcbuild up --cpu-percent 10", false},
		{"dcbuild up --io-maxbandwidth 1mb", false},
		{"dcbuild up --io-maxiops 10", false},
		{"dcbuild up --umask 0022", false},
		{"dcbuild up --kernel-memory 64m", false},

		{"dcbuild up --blkio-weight-device /dev/sample:10", false},
		{"dcbuild up --device-read-bps /dev/sample:10", false},
		{"dcbuild up --device-write-bps /dev/sample:10", false},
		{"dcbuild up --device-read-iops /dev/sample:10", false},
		{"dcbuild up --device-write-iops /dev/sample:10", false},

		{"dcbuild up --cpu-shares 512", false},
		{"dcbuild up --pids-limit 8", false},
		{"dcbuild up --oom-score-adj 100", false},
		{"dcbuild up --oom-kill-disable", false},
		{"dcbuild up --cpu-quota 50000", false},
		{"dcbuild up --cpu-rt-period 100000", false},
		{"dcbuild up --cpu-rt-runtime 50000", false},
		{"dcbuild up --log-opt tag=sample", false},
		{"dcbuild up --env-file values", false},
		{"dcbuild up --label-file values", false},
		{"dcbuild skills --dir x", false},
		{"dcbuild features generate-docs --namespace example/collection --projectFolder .", true},
		{"dcbuild features generate-docs --namespace example/collection --projectMissing .", false},
	} {
		problems := checkCommand(root, commandWords(tc.line))
		if (len(problems) == 0) != tc.ok {
			t.Errorf("%q: problems %v, want ok=%v", tc.line, problems, tc.ok)
		}
	}
}

func TestDocumentedText(t *testing.T) {
	doc := "Run `dcbuild up --tty` with `--log-level` and `npm`.\n\n" +
		"```bash\nBUILDKIT_HOST=tcp://x:1 \\\n  dcbuild build --push\nnpm install --global x\n```\n" +
		"After `--keep`.\n"
	lines, spans := documentedText(doc)
	wantLines := []string{"dcbuild up --tty", "BUILDKIT_HOST=tcp://x:1    dcbuild build --push", "npm install --global x"}
	if strings.Join(lines, "|") != strings.Join(wantLines, "|") {
		t.Errorf("lines = %q, want %q", lines, wantLines)
	}
	if want := []string{"--log-level", "npm", "--keep"}; strings.Join(spans, "|") != strings.Join(want, "|") {
		t.Errorf("spans = %q, want %q", spans, want)
	}
	if got := strings.Join(commandWords(lines[1]), " "); got != "build --push" {
		t.Errorf("commandWords skipped the environment prefix wrongly: %q", got)
	}
	if commandWords(lines[2]) != nil {
		t.Errorf("npm line read as a dcbuild command")
	}
}

// documentedText returns the code-block lines, with continuations joined, and
// the inline code spans outside code blocks. Inline spans that hold a command
// line are returned as lines too.
func documentedText(doc string) (lines, spans []string) {
	inFence, pending := false, ""
	for _, line := range strings.Split(doc, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			inFence = !inFence
			continue
		}
		if inFence {
			if strings.HasSuffix(line, "\\") {
				pending += strings.TrimSuffix(line, "\\") + " "
				continue
			}
			lines = append(lines, pending+line)
			pending = ""
			continue
		}
		for _, m := range inlineCode.FindAllStringSubmatch(line, -1) {
			if strings.HasPrefix(m[1], "dcbuild ") {
				lines = append(lines, m[1])
			} else {
				spans = append(spans, m[1])
			}
		}
	}
	return lines, spans
}

// commandWords returns the arguments of a dcbuild command line, or nil when the
// line does not run dcbuild. Leading environment assignments are skipped.
func commandWords(line string) []string {
	words := strings.Fields(line)
	for len(words) > 0 && envPrefix.MatchString(words[0]) {
		words = words[1:]
	}
	if len(words) == 0 || words[0] != "dcbuild" {
		return nil
	}
	return words[1:]
}

// checkCommand walks subcommands, then checks each flag before "--" against
// the selected command. initHelp has merged inherited flags into Flags.
func checkCommand(root *cobra.Command, args []string) []string {
	cmd, subcommands := root, true
	var problems []string
	for _, arg := range args {
		if arg == "--" {
			break
		}
		if strings.HasPrefix(arg, "--") {
			subcommands = false
			name := strings.SplitN(strings.TrimPrefix(arg, "--"), "=", 2)[0]
			if cmd.Flags().Lookup(name) == nil {
				problems = append(problems, cmd.CommandPath()+" has no --"+name)
			}
			continue
		}
		if !subcommands {
			continue
		}
		next := childNamed(cmd, arg)
		if next == nil {
			subcommands = false
			continue
		}
		cmd = next
	}
	return problems
}

func childNamed(cmd *cobra.Command, name string) *cobra.Command {
	for _, child := range cmd.Commands() {
		if child.Name() == name {
			return child
		}
	}
	return nil
}

// initHelp adds the help flag, which cobra otherwise adds only during
// execution.
func initHelp(cmd *cobra.Command) {
	cmd.InitDefaultHelpFlag()
	for _, child := range cmd.Commands() {
		initHelp(child)
	}
}

// hasFlag reports whether any command in the tree defines the flag.
func hasFlag(cmd *cobra.Command, name string) bool {
	if cmd.Flags().Lookup(name) != nil || cmd.PersistentFlags().Lookup(name) != nil {
		return true
	}
	for _, child := range cmd.Commands() {
		if hasFlag(child, name) {
			return true
		}
	}
	return false
}

// TestExecInvalidInvocationContract holds the documented exec contract for an
// invalid invocation: one JSON error result, empty stderr, and exit 2.
func TestExecInvalidInvocationContract(t *testing.T) {
	for _, args := range [][]string{{"exec"}, {"exec", "--not-a-flag", "--", "ls"}} {
		if _, stderr := invoke(t, 2, args...); stderr != "" {
			t.Errorf("%v: stderr = %q, want empty at the default log level", args, stderr)
		}
	}
}
