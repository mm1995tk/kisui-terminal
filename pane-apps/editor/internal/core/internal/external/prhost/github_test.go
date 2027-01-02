package prhost_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/external/prhost"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/prdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict/dicttest"
)

// A pull request whose base branch or head commit git would misread is not
// used.
func TestPullRequestGitWouldMisread(t *testing.T) {
	oid := strings.Repeat("a", 40)
	var base, head string
	standIn(t, "gh", func(run) printed {
		one, _ := json.Marshal(map[string]any{"number": 7, "baseRefName": base, "headRefOid": head})
		return said(string(one))
	})
	root := t.TempDir()
	for _, c := range []struct{ base, head string }{
		{base: "main", head: oid},
		{base: "release/1.2", head: oid},
		{base: "feature/x-y_z", head: oid},
		{base: "v1.0", head: oid},
		{base: "main", head: strings.Repeat("0123456789abcdef", 4)},
	} {
		base, head = c.base, c.head
		if pr, err := prhost.View(root, 7); err != nil || pr.BaseRefName != base || pr.HeadRefOid != head {
			t.Errorf("a pull request of %s onto %q is refused: %v", head, base, err)
		}
	}
	for _, c := range []struct{ base, head string }{
		{base: "--upload-pack=x", head: oid},
		{base: "", head: oid},
		{base: "+refs/heads/main:refs/heads/keep", head: oid},
		{base: "main:keep", head: oid},
		{base: "main^", head: oid},
		{base: "main~1", head: oid},
		{base: "main@{1}", head: oid},
		{base: "a..b", head: oid},
		{base: "ma*n", head: oid},
		{base: "ma?n", head: oid},
		{base: "ma[n", head: oid},
		{base: "ma\\n", head: oid},
		{base: "ma n", head: oid},
		{base: "ma\nn", head: oid},
		{base: "/main", head: oid},
		{base: "main/", head: oid},
		{base: "a//b", head: oid},
		{base: ".main", head: oid},
		{base: "a/.b", head: oid},
		{base: "main.lock", head: oid},
		{base: "main.", head: oid},
		{base: "@", head: oid},
		{base: "main", head: "--output=x"},
		{base: "main", head: strings.Repeat("g", 40)},
		{base: "main", head: oid[:39]},
	} {
		base, head = c.base, c.head
		if _, err := prhost.View(root, 7); err == nil || !dicttest.Is(msg.Of(err), dict.Dict.DiffBadPR) {
			t.Errorf("a pull request of %q onto %q is used: err = %v", head, base, err)
		}
	}
}

// fakeGH puts a gh in PATH that writes its arguments to a file (one per line,
// "--" after each run) and prints out. It returns the folder to run in and a
// function that reads what was written.
func fakeGH(t *testing.T, out string) (root string, calls func() string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in gh is a shell script")
	}
	bin, root := t.TempDir(), t.TempDir()
	log := filepath.Join(bin, "calls")
	script := "#!/bin/sh\nfor a in \"$@\"; do printf '%s\\n' \"$a\" >> \"$GH_CALLS\"; done\necho -- >> \"$GH_CALLS\"\ncat \"$GH_OUT\"\nexit \"$GH_EXIT\"\n"
	if err := os.WriteFile(filepath.Join(bin, "gh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "out"), []byte(out), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("GH_CALLS", log)
	t.Setenv("GH_OUT", filepath.Join(bin, "out"))
	t.Setenv("GH_EXIT", "0")
	return root, func() string {
		b, _ := os.ReadFile(log)
		os.Remove(log)
		return string(b)
	}
}

// The list, the lookup and the checkout of a pull request on GitHub run these
// gh commands, argument for argument.
func TestGitHubPRCommands(t *testing.T) {
	oid := strings.Repeat("a", 40)
	one := `{"id":"PR_1","number":7,"title":"t","url":"https://example/pr/7","headRefOid":"` + oid + `","headRefName":"feature","baseRefName":"main","state":"OPEN","isDraft":true,"author":{"login":"u"}}`
	root, calls := fakeGH(t, one)

	pr, err := prhost.View(root, 7)
	if err != nil {
		t.Fatal(err)
	}
	want := prdata.Info{
		ID:          "PR_1",
		Number:      7,
		Title:       "t",
		URL:         "https://example/pr/7",
		HeadRefOid:  oid,
		HeadRefName: "feature",
		BaseRefName: "main",
		State:       "OPEN",
		IsDraft:     true,
		Author: struct {
			Login string "json:\"login\""
		}{Login: "u"},
		Host: "",
	}
	if *pr != want {
		t.Errorf("pr = %+v", *pr)
	}
	if got, want := calls(), "pr\nview\n7\n--json\nid,number,title,url,headRefOid,headRefName,baseRefName,state,isDraft,author\n--\n"; got != want {
		t.Errorf("view 7 ran gh with %q", got)
	}
	if _, err := prhost.View(root, 0); err != nil {
		t.Fatal(err)
	}
	if got, want := calls(), "pr\nview\n--json\nid,number,title,url,headRefOid,headRefName,baseRefName,state,isDraft,author\n--\n"; got != want {
		t.Errorf("view of the branch ran gh with %q", got)
	}

	if err := prhost.Checkout(root, pr); err != nil {
		t.Fatal(err)
	}
	if got, want := calls(), "pr\ncheckout\n7\n--\n"; got != want {
		t.Errorf("checkout ran gh with %q", got)
	}

	root, calls = fakeGH(t, `[{"number":7,"title":"t","headRefName":"feature","isDraft":true,"author":{"login":"u"}},{"number":8}]`)
	prs, err := prhost.OfBranch(root, "feature")
	if err != nil || len(prs) != 2 || prs[0].Number != 7 || prs[0].Title != "t" || prs[0].HeadRefName != "feature" || !prs[0].IsDraft || prs[0].Author.Login != "u" || prs[1].Number != 8 {
		t.Errorf("prs = %+v, %v", prs, err)
	}
	if got, want := calls(), "pr\nlist\n--head\nfeature\n--json\nnumber,title,headRefName,isDraft,author\n--\n"; got != want {
		t.Errorf("the pull requests of a branch ran gh with %q", got)
	}
	if prs, err := prhost.List(root); err != nil || len(prs) != 2 || prs[1].Number != 8 {
		t.Errorf("list = %+v, %v", prs, err)
	}
	if got, want := calls(), "pr\nlist\n--limit\n100\n--json\nnumber,title,headRefName,isDraft,author\n--\n"; got != want {
		t.Errorf("the list ran gh with %q", got)
	}
}

// What gh says when it fails is the error, after the name of the command; a
// pull request git would misread is refused.
func TestGitHubPRErrors(t *testing.T) {
	root, _ := fakeGH(t, "")
	os.WriteFile(filepath.Join(filepath.Dir(os.Getenv("GH_OUT")), "gh"), []byte("#!/bin/sh\necho 'no pull requests found' >&2\necho more >&2\nexit 1\n"), 0o755)
	info := prdata.Info{
		Number:      7,
		ID:          "",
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
	pr := &info
	_, viewErr := prhost.View(root, 7)
	_, branchErr := prhost.OfBranch(root, "feature")
	_, listErr := prhost.List(root)
	for what, err := range map[string]error{"view": viewErr, "branch": branchErr, "list": listErr, "checkout": prhost.Checkout(root, pr)} {
		if err == nil || err.Error() != "gh: no pull requests found" {
			t.Errorf("%s: err = %v", what, err)
		}
	}

	root, _ = fakeGH(t, `{"id":"PR_1","number":7,"baseRefName":"--upload-pack=x","headRefOid":"`+strings.Repeat("a", 40)+`"}`)
	if _, err := prhost.View(root, 7); err == nil || !dicttest.In(msg.Of(err).String(), dict.Dict.DiffBadPR) {
		t.Errorf("err = %v", err)
	}
}
