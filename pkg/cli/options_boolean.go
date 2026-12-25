// relationships:
//
//	references: [cli, ../../reference/cli/src/spec-node/devContainersSpecCLI]
package cli

import (
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// listOption annotates a flag that takes space-separated values, as yargs's
// array options do.
const listOption = "list-option"

// listFlagValue holds a list option. It is nil until the option is given, and
// an empty value adds no element.
type listFlagValue struct{ values *[]string }

func (v listFlagValue) String() string { return "" }
func (v listFlagValue) Type() string   { return "strings" }
func (v listFlagValue) Set(value string) error {
	if *v.values == nil {
		*v.values = []string{}
	}
	if value != "" {
		*v.values = append(*v.values, value)
	}
	return nil
}

// booleanOptionArgs adapts yargs-parser's separated boolean values to pflag's
// equals form before Cobra selects a command. Only lowercase true and false
// are consumed (yargs-parser 21.1.1, build/lib/yargs-parser.js:232-246).
func booleanOptionArgs(root *cobra.Command, args []string) []string {
	out := make([]string, 0, len(args))
	cmd := root
	selecting := true
	seenDocumentation := map[*pflag.Flag]bool{}
	singleDocumentationObject := map[*pflag.Flag]bool{}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			out = append(out, args[i:]...)
			break
		}
		// The exec command owns every token from its first positional onward,
		// including boolean-looking values and flags (yargs-parser 21.1.1:358-361).
		if cmd.Name() == "exec" && (arg == "-" || !strings.HasPrefix(arg, "-")) {
			out = append(out, args[i:]...)
			break
		}
		// Cobra also merges inherited persistent flags here.
		cmd.InitDefaultHelpFlag()
		dotted := documentationDottedFlag(cmd, arg)
		if dotted != nil {
			documentationProperty(dotted, arg, args[i+1:])
		}
		if group, consumed, handled := documentationGroupedArgs(cmd, arg, args[i+1:]); handled {
			// Repeated property writes mutate a sole object. Once an ordinary
			// repeated value makes an array, yargs appends each dotted object.
			if dotted != nil && singleDocumentationObject[dotted] {
				i += consumed
				continue
			}
			// Revisit expanded tokens so the last flag can consume its value.
			args = append(append(append([]string{}, args[:i]...), group...), args[i+1+consumed:]...)
			arg = args[i]
		}
		var flag *pflag.Flag
		name, _, equals := strings.Cut(arg, "=")
		if strings.HasPrefix(name, "--") {
			name = strings.TrimPrefix(name, "--")
			flag = cmd.Flags().Lookup(name)
		} else if strings.HasPrefix(name, "-") && len(name) == 2 {
			flag = cmd.Flags().ShorthandLookup(name[1:])
		}
		if flag != nil {
			if flag.Annotations["documentation-no-value"] != nil {
				if dotted == nil {
					if value, handled := documentationOptionArg(flag, arg, args[i+1:]); handled {
						_, text, _ := strings.Cut(value, "=")
						documentationScalar(flag, text)
					} else if len(args[i+1:]) > 0 {
						documentationScalar(flag, args[i+1])
					}
				}
				singleDocumentationObject[flag] = dotted != nil && !seenDocumentation[flag]
				seenDocumentation[flag] = true
			}
			if value, handled := documentationOptionArg(flag, arg, args[i+1:]); handled {
				out = append(out, value)
				continue
			}
		}
		if flag != nil && flag.Annotations[listOption] != nil {
			// Each value up to the next option is another list element. An
			// option without one is present with an empty list.
			if equals {
				out = append(out, arg)
			} else if i+1 == len(args) || strings.HasPrefix(args[i+1], "-") {
				out = append(out, "--"+flag.Name+"=")
			}
			for i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
				i++
				out = append(out, "--"+flag.Name+"="+args[i])
			}
			continue
		}
		if flag != nil && !equals && i+1 < len(args) {
			next := args[i+1]
			if flag.Value.Type() == "bool" && (next == "true" || next == "false") {
				arg += "=" + next
				i++
			} else if flag.NoOptDefVal == "" {
				// Preserve non-boolean values, even when they look like flags or
				// subcommands. pflag consumes the next token for these options.
				out = append(out, arg, next)
				i++
				continue
			}
		}
		if selecting && !strings.HasPrefix(arg, "-") {
			selecting = false
			for _, child := range cmd.Commands() {
				if arg == child.Name() || child.HasAlias(arg) {
					cmd = child
					selecting = true
					break
				}
			}
		}
		out = append(out, arg)
	}
	return out
}
