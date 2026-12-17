package main

import (
	"errors"
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"github.com/unstablehumans/gateproof/internal/app"
	"github.com/unstablehumans/gateproof/internal/config"
	"github.com/unstablehumans/gateproof/internal/i18n"
)

func newInitCommand(translator *i18n.Translator) *cobra.Command {
	return &cobra.Command{
		Use:   "init",
		Short: translator.Message(i18n.DefaultLocale, "cli.init.short"),
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			_, err := io.WriteString(cmd.OutOrStdout(), config.Template())
			return err
		},
	}
}

func newValidateCommand(translator *i18n.Translator) *cobra.Command {
	var path string
	validate := &cobra.Command{
		Use:   "validate",
		Short: translator.Message(i18n.DefaultLocale, "cli.validate.short"),
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			locale, _ := cmd.Flags().GetString("locale")
			if path == "" {
				return exitError{usageError(cmd.ErrOrStderr(), translator, locale)}
			}
			application, err := app.New()
			if err != nil {
				return err
			}
			cfg, err := config.Load(path, nil)
			if err == nil {
				err = config.ValidateOrigin(cfg, !cmd.Flags().Changed("config"))
			}
			if err == nil {
				_, err = cfg.Validate(application.Languages(), application.Catalog(), application.Adapters())
			}
			if err != nil {
				var diagnostic *config.Diagnostic
				if !errors.As(err, &diagnostic) {
					return err
				}
				_, err = fmt.Fprintln(cmd.ErrOrStderr(), diagnostic.Message(translator, locale))
				if err != nil {
					return err
				}
				return exitError{2}
			}
			locale = i18n.ResolveLocale(locale, cfg.Locale)
			setOutputLocale(cmd.OutOrStdout(), locale)
			_, err = fmt.Fprintln(cmd.OutOrStdout(), translator.Message(locale, "cli.validate.success"))
			return err
		},
	}
	validate.Flags().StringVar(&path, "config", config.DefaultFile, translator.Message(i18n.DefaultLocale, "cli.flag.config"))
	return validate
}
