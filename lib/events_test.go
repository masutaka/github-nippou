package lib_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"github.com/google/go-github/v93/github"
	"github.com/masutaka/github-nippou/v4/lib"
)

func TestEventsCollect(t *testing.T) {
	const (
		beforeRange = "2026-12-23T23:59:59Z"
		inRange     = "2026-12-24T12:00:00Z"
		afterRange  = "2026-12-25T00:00:00Z"
	)
	sinceTime := time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC)
	untilTime := sinceTime.AddDate(0, 0, 1).Add(-time.Nanosecond)

	tests := []struct {
		name  string
		pages []string
		want  []string
	}{
		{
			name: "collects in-range events after a page that ends with an event before the range",
			pages: []string{
				"[" + issuesEvent(1, inRange) + "," + issuesEvent(2, beforeRange) + "]",
				"[" + issuesEvent(3, inRange) + "]",
			},
			want: []string{issueURL(1), issueURL(3)},
		},
		{
			name: "collects in-range events after an empty page",
			pages: []string{
				"[]",
				"[" + issuesEvent(1, inRange) + "]",
			},
			want: []string{issueURL(1)},
		},
		{
			name: "excludes events outside the range",
			pages: []string{
				"[" + issuesEvent(1, afterRange) + "," + issuesEvent(2, inRange) + "]",
				"[" + issuesEvent(3, beforeRange) + "]",
			},
			want: []string{issueURL(2)},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := newEventsClient(t, tt.pages)

			events, err := lib.NewEvents(context.Background(), client, "masutaka", sinceTime, untilTime, false).Collect()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			var got []string
			for _, event := range events {
				payload, err := event.ParsePayload()
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				got = append(got, payload.(*github.IssuesEvent).Issue.GetHTMLURL())
			}

			if !slices.Equal(got, tt.want) {
				t.Errorf("unexpected events: got %v, want %v", got, tt.want)
			}
		})
	}
}

// newEventsClient returns a client for a server that serves pages as the paginated events of masutaka.
func newEventsClient(t *testing.T, pages []string) *github.Client {
	t.Helper()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /users/masutaka/events", func(w http.ResponseWriter, r *http.Request) {
		var page int
		if _, err := fmt.Sscan(r.URL.Query().Get("page"), &page); err != nil || page < 1 || page > len(pages) {
			http.Error(w, "invalid page", http.StatusUnprocessableEntity)
			return
		}
		if page < len(pages) {
			w.Header().Set("Link", fmt.Sprintf(`<http://%s%s?page=%d>; rel="next"`, r.Host, r.URL.Path, page+1))
		}
		_, _ = fmt.Fprint(w, pages[page-1])
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	baseURL := server.URL + "/"
	client, err := github.NewClient(github.WithURLs(&baseURL, nil))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	return client
}

func issuesEvent(number int, createdAt string) string {
	return fmt.Sprintf(`{"type":"IssuesEvent","created_at":%q,"payload":{"issue":{"html_url":%q}}}`, createdAt, issueURL(number))
}

func issueURL(number int) string {
	return fmt.Sprintf("https://github.com/masutaka/github-nippou/issues/%d", number)
}
