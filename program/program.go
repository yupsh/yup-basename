// Package program describes the program yup-basename, which removes the directory of a name.
package program

import (
	"github.com/gloo-foo/cli"
	command "github.com/gloo-foo/cmd-basename"
)

const synopsis = `basename NAME [SUFFIX]
basename OPTION... NAME...

Print NAME with any leading directory components removed.
If specified, also remove a trailing SUFFIX.`

// New returns the description of the program.
func New() cli.Program[command.Settings] {
	return cli.Program[command.Settings]{
		Name:     "basename",
		Summary:  "strip directory and suffix from filenames",
		Synopsis: synopsis,
		Build:    build,
		Least:    1,
		Flags: []cli.Flag[command.Settings]{
			cli.Switch[command.Settings]("multiple", "a", "support multiple NAME arguments, treating each as a NAME"),
			cli.Text[command.BasenameSuffix]("suffix", "s", "remove a trailing SUFFIX; implies -a"),
		},
	}
}

// build reads the names from the operands. Without a flag the second one is the
// suffix.
func build(inv cli.Invocation[command.Settings]) (cli.Source, cli.Command, error) {
	names, options := inv.Operands, inv.Options
	if len(names) > 1 && !inv.Has("multiple") && len(options) == 0 {
		names, options = names[:1], []command.Option{command.BasenameSuffix(names[1])}
	}
	if extra := inv.Operands[len(names):]; len(extra) > 1 {
		return nil, nil, cli.ErrExtraOperand.With(nil, extra[1])
	}
	return cli.Words(names), command.Basename(options...), nil
}
