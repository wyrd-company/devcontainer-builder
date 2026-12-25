package runner

import (
	"context"
	"fmt"
	"io"

	"github.com/wyrd-company/devcontainer-builder/pkg/lifecycle"
)

// Execer is the per-container transport. Implementations bind a
// "where to run" (a docker container ID, a pod+container name, an SSH
// host) and translate ExecRequest into the appropriate underlying
// call.
//
// Implementations must:
//
//   - return ExecResult.ExitCode = 0 only when the command succeeded;
//   - capture stdout/stderr into the ExecResult buffers when the
//     corresponding Stdout/Stderr writer in the request is nil
//     (the runner relies on captured stdout for the home-directory
//     and container-env probes);
//   - stream to Stdout/Stderr when the writers are non-nil (the
//     runner uses this for lifecycle command output, where the user
//     wants to see progress live).
//
// Exec must release its connection and stream readers before returning on
// context cancellation. ProbeUserEnv cancels its exec after the upstream
// 10-second limit; lifecycle commands use the caller's context without a limit.
type Execer interface {
	// Exec executes req inside the target container and returns its output and exit code.
	Exec(ctx context.Context, req ExecRequest) (*ExecResult, error)
}

// ExecRequest is the transport-agnostic exec call.
type ExecRequest struct {
	// TerminalSize allocates a lifecycle PTY of [rows, columns]; nil uses pipes.
	TerminalSize *[2]uint
	// Cmd is the argv passed to the container. Lifecycle string
	// commands are wrapped with /bin/sh -c by the runner before they
	// reach the Execer.
	Cmd []string
	// User is the in-container user to run as ("uid[:gid]" or a
	// username). Empty means the container's default.
	User string
	// WorkDir is the cwd inside the container. Empty means the
	// container's default.
	WorkDir string
	// Env is layered on top of the container's existing environment
	// for this exec.
	Env map[string]string
	// Stdin / Stdout / Stderr are forwarded to/from the exec session.
	// nil stdin sends EOF immediately. nil stdout/stderr signals the
	// Execer that the runner wants captured output in the result.
	Stdin io.Reader
	// Stdout streams standard output from the command, or captures it into ExecResult when nil.
	Stdout io.Writer
	// Stderr streams standard error from the command, or captures it into ExecResult when nil.
	Stderr io.Writer
}

// ExecResult reports the outcome.
type ExecResult struct {
	// ExitCode is the process exit status returned by the command.
	ExitCode int
	// Stdout / Stderr are populated only when the corresponding writer
	// in the request was nil.
	Stdout []byte
	// Stderr holds captured standard error when ExecRequest.Stderr was nil.
	Stderr []byte
}

// Runtime is the per-container state the runner needs to gate phases
// idempotently. The host package fills it in once after start; the
// runner reads it.
type Runtime struct {
	// User is the lifecycle command user (typically dc.RemoteUser).
	// May be empty: the Execer falls back to the container's default.
	User string
	// Workdir is the cwd lifecycle commands run in.
	Workdir string
	// Env is layered on top of the container env for every lifecycle
	// exec.
	Env map[string]string
	// CreatedAt is the ISO-8601 timestamp marker for WhenOnce phases.
	// On docker, this is ContainerJSON.Created; on kubernetes,
	// pod.CreationTimestamp serialized to RFC3339Nano. Any stable
	// per-creation string works as long as it changes when the
	// container is recreated.
	CreatedAt string
	// StartedAt is the marker for WhenStart phases. Docker uses
	// State.StartedAt; kubernetes uses pod.Status.StartTime. Must
	// change every time the container restarts so postStart re-runs.
	StartedAt string
	// UserDataFolder is the in-container directory that holds the
	// per-hook marker files. Use lifecycle.UserDataFolder(homeDir, "")
	// to get the default.
	UserDataFolder string
	// Dotfiles, when its Repository is set, installs the user's dotfiles
	// after postCreateCommand, once per container. Leave it zero when
	// lifecycle commands are skipped, as upstream does.
	Dotfiles Dotfiles
	// Lifecycle selects stop points and prebuild marker behavior.
	Lifecycle LifecycleControls
}

// Options configure logging and default output streams.
type Options struct {
	// TerminalSize supplies the lifecycle PTY size [rows, columns].
	TerminalSize *[2]uint
	// Logger receives informational messages ("running postCreate
	// [from devcontainer.json]", "skipping ... marker up to date").
	// nil discards.
	Logger func(format string, args ...any)
	// Stdout / Stderr are the default sinks for lifecycle command
	// output. Per-parallel-command output is captured and replayed
	// here under a banner — no interleaving — matching upstream's
	// printMode='off' behavior.
	Stdout io.Writer
	// Stderr is the default writer for lifecycle command standard error.
	Stderr io.Writer
}

// PhaseResult reports whether a planned phase executed or was skipped by
// marker checks.
type PhaseResult struct {
	// Phase is the planned lifecycle phase that was evaluated.
	Phase lifecycle.Phase
	// Ran reports whether the phase's command executed rather than being skipped by marker checks.
	Ran bool
}

// RunResult is the structured result of a lifecycle run.
type RunResult struct {
	// Result is the terminal reason; empty if the lifecycle run failed.
	Result StopReason
	// Phases records the evaluation and execution outcome for each planned phase in order.
	Phases []PhaseResult
	// Dotfiles reports the dotfiles step; a failure there is not an error.
	Dotfiles DotfilesOutcome
}

// RanPhases returns only phases whose lifecycle command actually executed.
func (r RunResult) RanPhases() []lifecycle.Phase {
	out := make([]lifecycle.Phase, 0, len(r.Phases))
	for _, p := range r.Phases {
		if p.Ran {
			out = append(out, p.Phase)
		}
	}
	return out
}

// Run executes plan against execer in order, observing markers to skip
// phases that have already run. The first phase that returns a
// non-nil error short-circuits with a wrapped error identifying the
// hook and origin.
func Run(ctx context.Context, execer Execer, plan []lifecycle.Phase, rt Runtime, opts Options) error {
	_, err := RunWithResult(ctx, execer, plan, rt, opts)
	return err
}

// RunWithResult is Run plus executed/skipped phases and the successful stop reason.
func RunWithResult(ctx context.Context, execer Execer, plan []lifecycle.Phase, rt Runtime, opts Options) (*RunResult, error) {
	if execer == nil {
		return nil, fmt.Errorf("runner: Execer is required")
	}
	plan, allowDotfiles, reason := rt.Lifecycle.selectPlan(plan)
	result := &RunResult{Phases: make([]PhaseResult, 0, len(plan))}
	// Like upstream, a hook's marker is checked once; the decision covers
	// every command of that hook.
	decided := map[lifecycle.Hook]bool{}
	// Upstream installs dotfiles after postCreateCommand, before postStart.
	dotfilesPending := allowDotfiles && rt.Dotfiles.Repository != ""
	for _, p := range plan {
		if dotfilesPending && (p.Hook == lifecycle.HookPostStart || p.Hook == lifecycle.HookPostAttach) {
			result.Dotfiles = installDotfiles(ctx, execer, rt, opts)
			dotfilesPending = false
		}
		doRun, ok := decided[p.Hook]
		if !ok {
			var err error
			doRun, err = shouldRunPhase(ctx, execer, p, rt)
			if err != nil {
				return result, fmt.Errorf("%s [%s]: %w", p.Hook, p.Origin.Source, err)
			}
			decided[p.Hook] = doRun
		}
		ran, err := runPhase(ctx, execer, p, rt, opts, doRun)
		if err != nil {
			return result, fmt.Errorf("%s [%s]: %w", p.Hook, p.Origin.Source, err)
		}
		result.Phases = append(result.Phases, PhaseResult{Phase: p, Ran: ran})
	}
	if dotfilesPending {
		result.Dotfiles = installDotfiles(ctx, execer, rt, opts)
	}
	result.Result = reason
	return result, nil
}

func logf(opts Options, format string, args ...any) {
	if opts.Logger != nil {
		opts.Logger(format, args...)
	}
}
