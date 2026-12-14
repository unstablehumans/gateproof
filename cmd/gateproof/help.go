package main

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/unstablehumans/gateproof/internal/i18n"
)

func newHelpCommand(root *cobra.Command, translator *i18n.Translator) *cobra.Command {
	return &cobra.Command{
		Use: "help [command]",
		RunE: func(cmd *cobra.Command, args []string) error {
			target, rest, err := root.Find(args)
			if err != nil || len(rest) != 0 {
				locale, _ := cmd.Flags().GetString("locale")
				return exitError{usageError(cmd.ErrOrStderr(), translator, locale)}
			}
			return target.Help()
		},
	}
}

func helpText(cmd *cobra.Command, translator *i18n.Translator, locale string) string {
	message := func(key string) string { return translator.Message(locale, key) }
	short := func(c *cobra.Command) string {
		if c == c.Root() {
			return message("cli.root.short")
		}
		return message("cli." + c.Name() + ".short")
	}
	var text strings.Builder
	fmt.Fprintf(&text, "%s\n\n%s\n  %s", short(cmd), message("cli.help.usage"), cmd.CommandPath())
	if cmd.HasSubCommands() {
		fmt.Fprintf(&text, " %s", message("cli.help.command"))
	} else if _, args, ok := strings.Cut(cmd.Use, " "); ok {
		fmt.Fprintf(&text, " %s", args)
	}
	fmt.Fprintf(&text, " %s\n", message("cli.help.options"))
	if cmd.HasSubCommands() {
		fmt.Fprintf(&text, "\n%s\n", message("cli.help.commands"))
		for _, sub := range cmd.Commands() {
			if !sub.Hidden {
				fmt.Fprintf(&text, "  %-12s  %s\n", sub.Name(), short(sub))
			}
		}
	}
	fmt.Fprintf(&text, "\n%s\n", message("cli.help.flags"))
	cmd.InitDefaultHelpFlag()
	cmd.Flags().VisitAll(func(flag *pflag.Flag) {
		if !flag.Hidden {
			name := "--" + flag.Name
			if flag.Shorthand != "" {
				name = "-" + flag.Shorthand + ", " + name
			}
			key := fmt.Sprintf("cli.flag.%s", strings.ReplaceAll(flag.Name, "-", "_"))
			if cmd.Name() == "scan" && flag.Name == "format" {
				key = "cli.scan.format"
			}
			fmt.Fprintf(&text, "  %-24s %s\n", name, message(key))
		}
	})
	return text.String()
}
