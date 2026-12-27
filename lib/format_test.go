package lib_test

import (
	"context"
	"testing"

	"github.com/google/go-github/v93/github"
	"github.com/masutaka/github-nippou/v4/lib"
)

func TestFormatAll(t *testing.T) {
	issue := github.Issue{
		State:   new("closed"),
		Title:   new("イベントを取得できないことがある"),
		User:    &github.User{Login: new("masutaka")},
		HTMLURL: new("https://github.com/masutaka/github-nippou/issues/1"),
	}
	pr := github.PullRequest{
		State:   new("closed"),
		Title:   new("Bundle Update on 2015-10-04"),
		User:    &github.User{Login: new("deppbot")},
		HTMLURL: new("https://github.com/masutaka/github-nippou/pull/31"),
		Merged:  new(true),
	}
	discussion := github.Discussion{
		State:   new("closed"),
		Title:   new("ロードマップ募集"),
		User:    &github.User{Login: new("masutaka")},
		HTMLURL: new("https://github.com/masutaka/github-nippou/discussions/2"),
	}
	lines := lib.Lines{
		lib.NewLineByIssue("masutaka/github-nippou", issue),
		lib.NewLineByPullRequest("masutaka/github-nippou", pr),
		lib.NewLineByDiscussion("masutaka/github-nippou", discussion),
	}
	settings := lib.Settings{}
	if err := settings.Init("", ""); err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	f := lib.NewFormat(ctx, nil, settings, false)

	result, err := f.All(lines)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	expected := `
### masutaka/github-nippou

* [ロードマップ募集](https://github.com/masutaka/github-nippou/discussions/2) by @[masutaka](https://github.com/masutaka) **closed!**
* [イベントを取得できないことがある](https://github.com/masutaka/github-nippou/issues/1) by @[masutaka](https://github.com/masutaka) **closed!**
* [Bundle Update on 2015-10-04](https://github.com/masutaka/github-nippou/pull/31) by @[deppbot](https://github.com/deppbot) **merged!**
`

	if result != expected {
		t.Errorf("unexpected result: got %q, want %q", result, expected)
	}
}

func TestAllWithInvalidTemplate(t *testing.T) {
	lines := lib.Lines{
		lib.NewLineByIssue("masutaka/github-nippou", github.Issue{
			State:   new("closed"),
			Title:   new("title"),
			User:    &github.User{Login: new("masutaka")},
			HTMLURL: new("https://github.com/masutaka/github-nippou/issues/1"),
		}),
	}

	tests := []struct {
		name    string
		subject string
		line    string
	}{
		{name: "subject", subject: "{{.subject.foo}}", line: "* %{title}"},
		{name: "line", subject: "### %{subject}", line: "* {{.title.foo}}"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			settings := lib.Settings{}
			settings.Format.Subject = tt.subject
			settings.Format.Line = tt.line

			f := lib.NewFormat(context.Background(), nil, settings, false)

			if result, err := f.All(lines); err == nil {
				t.Errorf("expected an error but got result %q", result)
			}
		})
	}
}
