package lib

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"

	// Import ./config/*
	_ "github.com/masutaka/github-nippou/v4/statik"

	"github.com/google/go-github/v93/github"
	"github.com/rakyll/statik/fs"
	"go.yaml.in/yaml/v4"
	"golang.org/x/oauth2"
)

// Settings has configure
type Settings struct {
	Format struct {
		Subject string
		Line    string
	}
	Dictionary struct {
		Status struct {
			Merged string
			Closed string
		}
	}
	URL string
}

// Init initializes Settings
func (s *Settings) Init(gistID string, accessToken string) error {
	var content string
	var err error

	if gistID != "" {
		ctx := context.Background()
		client, err := getClient(ctx, accessToken)
		if err != nil {
			return err
		}
		gist, _, err := client.Gists.Get(ctx, gistID)
		if err != nil {
			return err
		}

		content = *gist.Files["settings.yml"].Content
		s.URL = *gist.HTMLURL
	} else {
		content, err = getDefaultSettingsYml()
		if err != nil {
			return err
		}
		s.URL = getDefaultSettingsURL()
	}

	return yaml.Unmarshal([]byte(content), s)
}

// getUser falls back to the owner of the client's access token
func getUser(ctx context.Context, client *github.Client) (string, error) {
	if os.Getenv("GITHUB_NIPPOU_USER") != "" {
		warnDeprecation("GITHUB_NIPPOU_USER", "Unset it to use the owner of the access token.")
		return os.Getenv("GITHUB_NIPPOU_USER"), nil
	}

	output, _ := exec.Command("git", "config", "github-nippou.user").Output()

	if len(output) >= 1 {
		warnDeprecation("github-nippou.user", "Run `git config --global --unset github-nippou.user` to use the owner of the access token.")
		return strings.TrimRight(string(output), "\n"), nil
	}

	user, response, err := client.Users.Get(ctx, "")
	if response != nil && response.StatusCode == http.StatusUnauthorized {
		return "", fmt.Errorf(`!!!! Failed to get the owner of the access token. Please check your access token. !!!!

%w`, err)
	}
	if err != nil {
		return "", err
	}

	return user.GetLogin(), nil
}

func getAccessToken() (string, error) {
	if os.Getenv("GITHUB_NIPPOU_ACCESS_TOKEN") != "" {
		warnDeprecation("GITHUB_NIPPOU_ACCESS_TOKEN", "Run `gh auth login` and unset it. In CI, install GitHub CLI and pass the token via GH_TOKEN.")
		return os.Getenv("GITHUB_NIPPOU_ACCESS_TOKEN"), nil
	}

	output, _ := exec.Command("git", "config", "github-nippou.token").Output()

	if len(output) >= 1 {
		warnDeprecation("github-nippou.token", "Run `gh auth login` and `git config --global --unset github-nippou.token`.")
		return strings.TrimRight(string(output), "\n"), nil
	}

	output, err := exec.Command("gh", "auth", "token", "--hostname", "github.com").Output()

	if err == nil && len(output) >= 1 {
		return strings.TrimRight(string(output), "\n"), nil
	}

	errText := `!!!! GitHub access token required. Please log in to GitHub CLI. !!!!

Install it from https://cli.github.com/ if needed, and execute the following command.

    $ gh auth login`

	return "", errors.New(errText)
}

// warningWriter is where deprecation warnings are written
var warningWriter io.Writer = os.Stderr

func warnDeprecation(name, migration string) {
	prefix := "warning:"
	if isColorTerminal(warningWriter) {
		// Yellow
		prefix = "\x1b[33m" + prefix + "\x1b[0m"
	}
	_, _ = fmt.Fprintf(warningWriter, "%s %s is deprecated and will be removed in v5.0.0\n  %s See https://github.com/masutaka/github-nippou/issues/379\n", prefix, name, migration)
}

// isColorTerminal reports whether w is a terminal that can show colors.
// Windows is excluded because legacy consoles show escape codes as is.
func isColorTerminal(w io.Writer) bool {
	if os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" || runtime.GOOS == "windows" {
		return false
	}
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

func getGistID() string {
	if os.Getenv("GITHUB_NIPPOU_SETTINGS_GIST_ID") != "" {
		return os.Getenv("GITHUB_NIPPOU_SETTINGS_GIST_ID")
	}

	output, _ := exec.Command("git", "config", "github-nippou.settings-gist-id").Output()

	if len(output) == 1 {
		return ""
	}

	return strings.TrimRight(string(output), "\n")
}

func getParallelNum() (int, error) {
	if os.Getenv("GITHUB_NIPPOU_THREAD_NUM") != "" {
		return strconv.Atoi(os.Getenv("GITHUB_NIPPOU_THREAD_NUM"))
	}

	output, _ := exec.Command("git", "config", "github-nippou.thread-num").Output()

	if len(output) >= 1 {
		return strconv.Atoi(strings.TrimRight(string(output), "\n"))
	}

	return 5, nil
}

func getClient(ctx context.Context, accessToken string) (*github.Client, error) {
	sts := oauth2.StaticTokenSource(
		&oauth2.Token{AccessToken: accessToken},
	)
	return github.NewClient(github.WithHTTPClient(oauth2.NewClient(ctx, sts)))
}

func getClientScopes(ctx context.Context, client *github.Client) ([]string, error) {
	_, response, err := client.Users.Get(ctx, "")
	if err != nil {
		return nil, err
	}
	return strings.Split(response.Header.Get("X-OAuth-Scopes"), ", "), nil
}

func createGist(ctx context.Context, client *github.Client) (*github.Gist, *github.Response, error) {
	content, err := getDefaultSettingsYml()
	if err != nil {
		return nil, nil, err
	}

	gistFiles := make(map[github.GistFilename]*github.CreateGistFile, 1)
	gistFiles["settings.yml"] = &github.CreateGistFile{
		Content: content,
	}

	gist := github.CreateGistRequest{
		Description: new("github-nippou settings"),
		Public:      new(true),
		Files:       gistFiles,
	}

	return client.Gists.Create(ctx, gist)
}

func getDefaultSettingsURL() string {
	return fmt.Sprintf("https://github.com/masutaka/github-nippou/blob/v%s/config/settings.yml", Version)
}

func getDefaultSettingsYml() (string, error) {
	statikFS, err := fs.New()
	if err != nil {
		return "", err
	}

	file, err := statikFS.Open("/settings.yml")
	if err != nil {
		return "", err
	}

	defer func() { _ = file.Close() }()

	yml, err := io.ReadAll(file)
	if err != nil {
		return "", err
	}

	return string(yml), nil
}
