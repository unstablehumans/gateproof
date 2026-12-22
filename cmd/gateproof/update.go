package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/cobra"
	"golang.org/x/mod/semver"

	"github.com/unstablehumans/gateproof/internal/i18n"
)

const releaseRepo = "unstablehumans/gateproof"

type githubRelease struct {
	Tag     string `json:"tag_name"`
	Preview bool   `json:"prerelease"`
	Draft   bool   `json:"draft"`
}

// x/mod also accepts short forms such as v1.2. Require all three components.
func validTag(tag string) bool {
	return semver.IsValid(tag) && semver.Canonical(tag)+semver.Build(tag) == tag
}

func selectRelease(all []githubRelease, current, pin string, preview bool) (string, error) {
	best := current
	tied := false
	for _, release := range all {
		tag := release.Tag
		if release.Draft || !validTag(tag) || release.Preview != (semver.Prerelease(tag) != "") {
			continue
		}
		if pin != "" {
			if tag == pin {
				return tag, nil
			}
			continue
		}
		if release.Preview && !preview && semver.Prerelease(current) == "" {
			continue
		}
		switch semver.Compare(tag, best) {
		case 1:
			best, tied = tag, false
		case 0:
			if best != current && best != tag {
				tied = true
			}
		}
	}
	if pin != "" || tied {
		return "", errors.New("no unique release")
	}
	return best, nil
}

func fetch(ctx context.Context, client *http.Client, url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		_ = resp.Body.Close()
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return resp, nil
}

func readSmall(resp *http.Response, max int64) ([]byte, error) {
	defer func() { _ = resp.Body.Close() }()
	data, err := io.ReadAll(io.LimitReader(resp.Body, max+1))
	if int64(len(data)) > max {
		return nil, errors.New("response too large")
	}
	return data, err
}

func published(ctx context.Context, client *http.Client) ([]githubRelease, error) {
	var all []githubRelease
	for page := 1; page <= 100; page++ {
		// Never follow a server-supplied pagination URL.
		url := fmt.Sprintf("https://api.github.com/repos/%s/releases?per_page=100&page=%d", releaseRepo, page)
		resp, err := fetch(ctx, client, url)
		if err != nil {
			return nil, err
		}
		data, err := readSmall(resp, 16<<20)
		if err != nil {
			return nil, err
		}
		var releases []githubRelease
		if err := json.Unmarshal(data, &releases); err != nil || releases == nil {
			return nil, errors.New("invalid releases page")
		}
		all = append(all, releases...)
		if !strings.Contains(strings.Join(resp.Header.Values("Link"), ","), `rel="next"`) {
			return all, nil
		}
	}
	return nil, errors.New("too many release pages")
}

func releaseRedirect(req *http.Request, via []*http.Request) error {
	host := req.URL.Host
	if len(via) >= 5 || req.URL.Scheme != "https" || req.URL.User != nil ||
		(via[0].URL.Host == "api.github.com" || (host != "github.com" && host != "release-assets.githubusercontent.com" && host != "objects.githubusercontent.com")) {
		return errors.New("unexpected release redirect")
	}
	return nil
}

func newUpdateCommand(tr *i18n.Translator, current string, transport http.RoundTripper) *cobra.Command {
	var check, preview bool
	var pin string
	cmd := &cobra.Command{
		Use: "update", Short: tr.Message(i18n.DefaultLocale, "cli.update.short"), Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			locale, _ := cmd.Flags().GetString("locale")
			message := func(key string) string { return tr.Message(locale, key) }
			fail := func(key string) error {
				_, _ = fmt.Fprintln(cmd.ErrOrStderr(), message(key))
				return exitError{4}
			}
			if cmd.Flags().Changed("version") && !validTag(pin) {
				_, _ = fmt.Fprintln(cmd.ErrOrStderr(), message("cli.update.invalid"))
				return exitError{2}
			}
			if !validTag(current) {
				return fail("cli.update.source")
			}
			ctx, stop := signal.NotifyContext(cmd.Context(), syscall.SIGINT, syscall.SIGTERM)
			defer stop()
			ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
			defer cancel()
			client := &http.Client{Transport: transport, CheckRedirect: releaseRedirect, Timeout: 90 * time.Second}
			var installed installation
			if !check {
				installed = runningInstallation()
			}
			releases, err := published(ctx, client)
			if err != nil {
				return fail("cli.update.network")
			}
			target, err := selectRelease(releases, current, pin, preview)
			if err != nil {
				return fail("cli.update.selection")
			}
			label := "cli.update.selected"
			switch {
			case current == target:
				label = "cli.update.unchanged"
			case !check:
				if err := installed.replace(ctx, client, target, (*os.Root).Rename); err != nil {
					if errors.Is(err, errUnsafeInstall) {
						return fail("cli.update.protected")
					}
					return fail("cli.update.failed")
				}
				label = "cli.update.installed"
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "%s: %s\n%s: %s\n", message("cli.update.current"), current, message(label), target)
			return err
		},
	}
	cmd.Flags().BoolVar(&check, "check", false, tr.Message(i18n.DefaultLocale, "cli.flag.check"))
	cmd.Flags().BoolVar(&preview, "prerelease", false, tr.Message(i18n.DefaultLocale, "cli.flag.prerelease"))
	cmd.Flags().StringVar(&pin, "version", "", tr.Message(i18n.DefaultLocale, "cli.flag.version"))
	return cmd
}
