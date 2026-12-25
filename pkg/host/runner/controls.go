// relationships:
//
//	references: [runner, ../../lifecycle/lifecycle]
package runner

import "github.com/wyrd-company/devcontainer-builder/pkg/lifecycle"

// StopReason identifies the successful terminal boundary, independent of whether
// commands were configured or skipped by markers. Values match the upstream CLI.
type StopReason string

const (
	// SkipNonBlocking indicates execution stopped at the configured WaitFor hook.
	SkipNonBlocking StopReason = "skipNonBlocking"
	// Prebuild indicates execution stopped after the updateContentCommand phase.
	Prebuild StopReason = "prebuild"
	// StopForPersonalization indicates execution stopped after the postCreateCommand phase and dotfiles.
	StopForPersonalization StopReason = "stopForPersonalization"
	// Done indicates all planned lifecycle phases ran to completion.
	Done StopReason = "done"
)

// LifecycleControls select upstream lifecycle stop points. Later commands are
// omitted, not started in the background. WaitFor comes from merged metadata.
type LifecycleControls struct {
	// SkipNonBlocking stops lifecycle execution after the hook named by WaitFor.
	SkipNonBlocking bool
	// Prebuild stops lifecycle execution after updateContentCommand.
	Prebuild bool
	// StopForPersonalization stops lifecycle execution after postCreateCommand and dotfiles installation.
	StopForPersonalization bool
	// WaitFor names the lifecycle hook boundary used when SkipNonBlocking is true, defaulting to updateContentCommand.
	WaitFor string
}

// selectPlan applies boundaries even when the boundary hook has no commands.
// Dotfiles run after postCreate and before the personalization stop point.
func (c LifecycleControls) selectPlan(plan []lifecycle.Phase) ([]lifecycle.Phase, bool, StopReason) {
	limit := 5
	reason := Done
	if c.SkipNonBlocking {
		waitFor := c.WaitFor
		if waitFor == "" {
			waitFor = string(lifecycle.HookUpdateContent)
		}
		limit = hookOrder(lifecycle.Hook(waitFor))
		if limit < 5 {
			reason = SkipNonBlocking
		}
	}
	if c.Prebuild && limit > 2 {
		limit = 2
		reason = Prebuild
	}
	if c.StopForPersonalization && limit > 3 {
		limit = 3
		reason = StopForPersonalization
	}
	selected := make([]lifecycle.Phase, 0, len(plan))
	for _, p := range plan {
		if hookOrder(p.Hook) <= limit {
			selected = append(selected, p)
		}
	}
	// A waitFor postCreate stop precedes dotfiles; personalization follows it.
	dotfiles := limit >= 3 && !(c.SkipNonBlocking && c.WaitFor == string(lifecycle.HookPostCreate))
	return selected, dotfiles, reason
}

func hookOrder(h lifecycle.Hook) int {
	switch h {
	case "initializeCommand":
		return 0
	case lifecycle.HookOnCreate:
		return 1
	case lifecycle.HookUpdateContent:
		return 2
	case lifecycle.HookPostCreate:
		return 3
	case lifecycle.HookPostStart:
		return 4
	default:
		return 5
	}
}
