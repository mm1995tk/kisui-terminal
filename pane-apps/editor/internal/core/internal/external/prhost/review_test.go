package prhost_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/external/prhost"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/prdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/prline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict/dicttest"
)

// stubGH puts a gh in PATH for the test, which answers a request to the
// GraphQL API as f does. It returns the queries so far.
func stubGH(t *testing.T, f func(req map[string]any) string) *[]string {
	t.Helper()
	var queries []string
	standIn(t, "gh", func(r run) printed {
		var req map[string]any
		if err := json.Unmarshal([]byte(r.Stdin), &req); err != nil {
			t.Errorf("ran gh %v with %q: %v", r.Args, r.Stdin, err)
			return said("")
		}
		queries = append(queries, req["query"].(string))
		return said(f(req))
	})
	return &queries
}

func TestSubmitReviewBuildsAndCleansUp(t *testing.T) {
	info := prdata.Info{
		ID:          "PR",
		Number:      1,
		HeadRefOid:  "abc",
		URL:         "https://example/pr/1",
		Title:       "",
		HeadRefName: "",
		BaseRefName: "",
		State:       "",
		IsDraft:     false,
		Author: struct {
			Login string "json:\"login\""
		}{Login: ""},
		Host: "",
	}
	pr := &info
	threads := []*prdata.Thread{
		{
			Path:     "a.go",
			Lines:    prline.Lines(prline.Head, 3, 5),
			Comments: []prdata.Comment{{Body: "range", Author: "", Created: time.Time{}}},
			ID:       "",
			File:     false,
			Resolved: false,
			Outdated: false,
			Pending:  false,
		},
		{
			Path:     "b.go",
			File:     true,
			Comments: []prdata.Comment{{Body: "file", Author: "", Created: time.Time{}}},
			ID:       "",
			Lines:    prline.Range{},
			Resolved: false,
			Outdated: false,
			Pending:  false,
		},
	}
	q := stubGH(t, func(req map[string]any) string {
		s := req["query"].(string)
		switch {
		case strings.Contains(s, "reviews(states: PENDING"):
			return `{"data":{"node":{"reviews":{"nodes":[]}}}}`
		case strings.Contains(s, "addPullRequestReview("):
			return `{"data":{"addPullRequestReview":{"pullRequestReview":{"id":"R1"}}}}`
		}
		return `{"data":{}}`
	})
	if err := prhost.Submit("", pr, "COMMENT", "body", threads); err != nil {
		t.Fatal(err)
	}
	all := strings.Join(*q, "\n")
	for _, s := range []string{"startLine: $start, startSide: RIGHT", "subjectType: FILE", "submitPullRequestReview", "$body: String"} {
		if !strings.Contains(all, s) {
			t.Errorf("queries lack %q", s)
		}
	}
	if strings.Contains(all, "deletePullRequestReview") {
		t.Error("deleted a review that was sent")
	}

	// a failing thread deletes the draft
	q = stubGH(t, func(req map[string]any) string {
		s := req["query"].(string)
		switch {
		case strings.Contains(s, "reviews(states: PENDING"):
			return `{"data":{"node":{"reviews":{"nodes":[]}}}}`
		case strings.Contains(s, "addPullRequestReview("):
			return `{"data":{"addPullRequestReview":{"pullRequestReview":{"id":"R1"}}}}`
		case strings.Contains(s, "addPullRequestReviewThread"):
			return `{"errors":[{"message":"line must be part of the diff"}]}`
		}
		return `{"data":{}}`
	})
	if err := prhost.Submit("", pr, "COMMENT", "", threads); err == nil || !strings.Contains(err.Error(), "a.go") {
		t.Errorf("err = %v", err)
	}
	if !strings.Contains(strings.Join(*q, "\n"), "deletePullRequestReview") {
		t.Error("draft not deleted after a failure")
	}

	// a draft left on GitHub stops the send before anything is created
	q = stubGH(t, func(req map[string]any) string {
		return `{"data":{"node":{"reviews":{"nodes":[{"viewerDidAuthor":true}]}}}}`
	})
	if err := prhost.Submit("", pr, "APPROVE", "", nil); err == nil || !dicttest.In(msg.Of(err).String(), dict.Dict.GitHubPendingDraft) {
		t.Errorf("err = %v", err)
	}
	if len(*q) != 1 {
		t.Errorf("%d queries after finding a draft", len(*q))
	}
}

func TestLoadReviewReadsEveryPage(t *testing.T) {
	stubGH(t, func(req map[string]any) string {
		vars := req["variables"].(map[string]any)
		after, _ := vars["after"].(string)
		if strings.Contains(req["query"].(string), "reviewThreads") {
			if after == "" {
				return `{"data":{"node":{"reviewThreads":{"pageInfo":{"hasNextPage":true,"endCursor":"c1"},"nodes":[{"id":"T1","path":"a","line":3,"diffSide":"RIGHT","subjectType":"LINE","comments":{"nodes":[{"body":"x","author":{"login":"u"}}]}}]}}}}`
			}
			return `{"data":{"node":{"reviewThreads":{"pageInfo":{"hasNextPage":false},"nodes":[{"id":"T2","path":"b","line":null,"diffSide":"RIGHT","subjectType":"FILE","comments":{"nodes":[{"body":"y","author":null}]}}]}}}}`
		}
		if after == "" {
			return `{"data":{"node":{"files":{"pageInfo":{"hasNextPage":true,"endCursor":"f1"},"nodes":[{"path":"a","viewerViewedState":"VIEWED"}]}}}}`
		}
		return `{"data":{"node":{"files":{"pageInfo":{"hasNextPage":false},"nodes":[{"path":"b","viewerViewedState":"VIEWED"},{"path":"c","viewerViewedState":"UNVIEWED"}]}}}}`
	})
	info := prdata.Info{
		ID:          "PR",
		Number:      0,
		Title:       "",
		URL:         "",
		HeadRefOid:  "",
		HeadRefName: "",
		BaseRefName: "",
		State:       "",
		IsDraft:     false,
		Author: struct {
			Login string "json:\"login\""
		}{Login: ""},
		Host: "",
	}
	d, err := prhost.LoadReview("", &info)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Threads) != 2 || !d.Threads[1].File || d.Threads[1].Outdated || d.Threads[1].Comments[0].Author != "ghost" {
		t.Errorf("threads = %+v", d.Threads)
	}
	if !d.Viewed["a"] || !d.Viewed["b"] || d.Viewed["c"] {
		t.Errorf("viewed = %v", d.Viewed)
	}
}
