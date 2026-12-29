package prhost

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/prdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict/dicttest"
)

// A pull request whose base branch or head commit git would misread is not
// used.
func TestUsablePR(t *testing.T) {
	oid := strings.Repeat("a", 40)
	for _, base := range []string{"main", "release/1.2", "feature/x-y_z", "v1.0"} {
		info := prdata.Info{
			BaseRefName: base,
			HeadRefOid:  oid,
			ID:          "",
			Number:      0,
			Title:       "",
			URL:         "",
			HeadRefName: "",
			State:       "",
			IsDraft:     false,
			Author: struct {
				Login string "json:\"login\""
			}{Login: ""},
			Host: "",
		}
		if !usablePR(&info) {
			t.Errorf("a pull request onto %q is refused", base)
		}
	}
	for _, bad := range []*prdata.Info{
		{
			BaseRefName: "--upload-pack=x",
			HeadRefOid:  oid,
			ID:          "",
			Number:      0,
			Title:       "",
			URL:         "",
			HeadRefName: "",
			State:       "",
			IsDraft:     false,
			Author: struct {
				Login string "json:\"login\""
			}{Login: ""},
			Host: "",
		},
		{
			BaseRefName: "",
			HeadRefOid:  oid,
			ID:          "",
			Number:      0,
			Title:       "",
			URL:         "",
			HeadRefName: "",
			State:       "",
			IsDraft:     false,
			Author: struct {
				Login string "json:\"login\""
			}{Login: ""},
			Host: "",
		},
		{
			BaseRefName: "+refs/heads/main:refs/heads/keep",
			HeadRefOid:  oid,
			ID:          "",
			Number:      0,
			Title:       "",
			URL:         "",
			HeadRefName: "",
			State:       "",
			IsDraft:     false,
			Author: struct {
				Login string "json:\"login\""
			}{Login: ""},
			Host: "",
		},
		{
			BaseRefName: "main:keep",
			HeadRefOid:  oid,
			ID:          "",
			Number:      0,
			Title:       "",
			URL:         "",
			HeadRefName: "",
			State:       "",
			IsDraft:     false,
			Author: struct {
				Login string "json:\"login\""
			}{Login: ""},
			Host: "",
		},
		{
			BaseRefName: "main^",
			HeadRefOid:  oid,
			ID:          "",
			Number:      0,
			Title:       "",
			URL:         "",
			HeadRefName: "",
			State:       "",
			IsDraft:     false,
			Author: struct {
				Login string "json:\"login\""
			}{Login: ""},
			Host: "",
		},
		{
			BaseRefName: "main~1",
			HeadRefOid:  oid,
			ID:          "",
			Number:      0,
			Title:       "",
			URL:         "",
			HeadRefName: "",
			State:       "",
			IsDraft:     false,
			Author: struct {
				Login string "json:\"login\""
			}{Login: ""},
			Host: "",
		},
		{
			BaseRefName: "main@{1}",
			HeadRefOid:  oid,
			ID:          "",
			Number:      0,
			Title:       "",
			URL:         "",
			HeadRefName: "",
			State:       "",
			IsDraft:     false,
			Author: struct {
				Login string "json:\"login\""
			}{Login: ""},
			Host: "",
		},
		{
			BaseRefName: "a..b",
			HeadRefOid:  oid,
			ID:          "",
			Number:      0,
			Title:       "",
			URL:         "",
			HeadRefName: "",
			State:       "",
			IsDraft:     false,
			Author: struct {
				Login string "json:\"login\""
			}{Login: ""},
			Host: "",
		},
		{
			BaseRefName: "ma*n",
			HeadRefOid:  oid,
			ID:          "",
			Number:      0,
			Title:       "",
			URL:         "",
			HeadRefName: "",
			State:       "",
			IsDraft:     false,
			Author: struct {
				Login string "json:\"login\""
			}{Login: ""},
			Host: "",
		},
		{
			BaseRefName: "ma?n",
			HeadRefOid:  oid,
			ID:          "",
			Number:      0,
			Title:       "",
			URL:         "",
			HeadRefName: "",
			State:       "",
			IsDraft:     false,
			Author: struct {
				Login string "json:\"login\""
			}{Login: ""},
			Host: "",
		},
		{
			BaseRefName: "ma[n",
			HeadRefOid:  oid,
			ID:          "",
			Number:      0,
			Title:       "",
			URL:         "",
			HeadRefName: "",
			State:       "",
			IsDraft:     false,
			Author: struct {
				Login string "json:\"login\""
			}{Login: ""},
			Host: "",
		},
		{
			BaseRefName: "ma\\n",
			HeadRefOid:  oid,
			ID:          "",
			Number:      0,
			Title:       "",
			URL:         "",
			HeadRefName: "",
			State:       "",
			IsDraft:     false,
			Author: struct {
				Login string "json:\"login\""
			}{Login: ""},
			Host: "",
		},
		{
			BaseRefName: "ma n",
			HeadRefOid:  oid,
			ID:          "",
			Number:      0,
			Title:       "",
			URL:         "",
			HeadRefName: "",
			State:       "",
			IsDraft:     false,
			Author: struct {
				Login string "json:\"login\""
			}{Login: ""},
			Host: "",
		},
		{
			BaseRefName: "ma\nn",
			HeadRefOid:  oid,
			ID:          "",
			Number:      0,
			Title:       "",
			URL:         "",
			HeadRefName: "",
			State:       "",
			IsDraft:     false,
			Author: struct {
				Login string "json:\"login\""
			}{Login: ""},
			Host: "",
		},
		{
			BaseRefName: "/main",
			HeadRefOid:  oid,
			ID:          "",
			Number:      0,
			Title:       "",
			URL:         "",
			HeadRefName: "",
			State:       "",
			IsDraft:     false,
			Author: struct {
				Login string "json:\"login\""
			}{Login: ""},
			Host: "",
		},
		{
			BaseRefName: "main/",
			HeadRefOid:  oid,
			ID:          "",
			Number:      0,
			Title:       "",
			URL:         "",
			HeadRefName: "",
			State:       "",
			IsDraft:     false,
			Author: struct {
				Login string "json:\"login\""
			}{Login: ""},
			Host: "",
		},
		{
			BaseRefName: "a//b",
			HeadRefOid:  oid,
			ID:          "",
			Number:      0,
			Title:       "",
			URL:         "",
			HeadRefName: "",
			State:       "",
			IsDraft:     false,
			Author: struct {
				Login string "json:\"login\""
			}{Login: ""},
			Host: "",
		},
		{
			BaseRefName: ".main",
			HeadRefOid:  oid,
			ID:          "",
			Number:      0,
			Title:       "",
			URL:         "",
			HeadRefName: "",
			State:       "",
			IsDraft:     false,
			Author: struct {
				Login string "json:\"login\""
			}{Login: ""},
			Host: "",
		},
		{
			BaseRefName: "a/.b",
			HeadRefOid:  oid,
			ID:          "",
			Number:      0,
			Title:       "",
			URL:         "",
			HeadRefName: "",
			State:       "",
			IsDraft:     false,
			Author: struct {
				Login string "json:\"login\""
			}{Login: ""},
			Host: "",
		},
		{
			BaseRefName: "main.lock",
			HeadRefOid:  oid,
			ID:          "",
			Number:      0,
			Title:       "",
			URL:         "",
			HeadRefName: "",
			State:       "",
			IsDraft:     false,
			Author: struct {
				Login string "json:\"login\""
			}{Login: ""},
			Host: "",
		},
		{
			BaseRefName: "main.",
			HeadRefOid:  oid,
			ID:          "",
			Number:      0,
			Title:       "",
			URL:         "",
			HeadRefName: "",
			State:       "",
			IsDraft:     false,
			Author: struct {
				Login string "json:\"login\""
			}{Login: ""},
			Host: "",
		},
		{
			BaseRefName: "@",
			HeadRefOid:  oid,
			ID:          "",
			Number:      0,
			Title:       "",
			URL:         "",
			HeadRefName: "",
			State:       "",
			IsDraft:     false,
			Author: struct {
				Login string "json:\"login\""
			}{Login: ""},
			Host: "",
		},
		{
			BaseRefName: "main",
			HeadRefOid:  "--output=x",
			ID:          "",
			Number:      0,
			Title:       "",
			URL:         "",
			HeadRefName: "",
			State:       "",
			IsDraft:     false,
			Author: struct {
				Login string "json:\"login\""
			}{Login: ""},
			Host: "",
		},
		{
			BaseRefName: "main",
			HeadRefOid:  strings.Repeat("g", 40),
			ID:          "",
			Number:      0,
			Title:       "",
			URL:         "",
			HeadRefName: "",
			State:       "",
			IsDraft:     false,
			Author: struct {
				Login string "json:\"login\""
			}{Login: ""},
			Host: "",
		},
	} {
		if usablePR(bad) {
			t.Errorf("%+v is used", *bad)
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

	pr, err := View(root, 7)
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
	if _, err := View(root, 0); err != nil {
		t.Fatal(err)
	}
	if got, want := calls(), "pr\nview\n--json\nid,number,title,url,headRefOid,headRefName,baseRefName,state,isDraft,author\n--\n"; got != want {
		t.Errorf("view of the branch ran gh with %q", got)
	}

	if err := Checkout(root, pr); err != nil {
		t.Fatal(err)
	}
	if got, want := calls(), "pr\ncheckout\n7\n--\n"; got != want {
		t.Errorf("checkout ran gh with %q", got)
	}

	root, calls = fakeGH(t, `[{"number":7,"title":"t","headRefName":"feature","isDraft":true,"author":{"login":"u"}},{"number":8}]`)
	prs, err := OfBranch(root, "feature")
	if err != nil || len(prs) != 2 || prs[0].Number != 7 || prs[0].Title != "t" || prs[0].HeadRefName != "feature" || !prs[0].IsDraft || prs[0].Author.Login != "u" || prs[1].Number != 8 {
		t.Errorf("prs = %+v, %v", prs, err)
	}
	if got, want := calls(), "pr\nlist\n--head\nfeature\n--json\nnumber,title,headRefName,isDraft,author\n--\n"; got != want {
		t.Errorf("the pull requests of a branch ran gh with %q", got)
	}
	if prs, err := List(root); err != nil || len(prs) != 2 || prs[1].Number != 8 {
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
	_, viewErr := View(root, 7)
	_, branchErr := OfBranch(root, "feature")
	_, listErr := List(root)
	for what, err := range map[string]error{"view": viewErr, "branch": branchErr, "list": listErr, "checkout": Checkout(root, pr)} {
		if err == nil || err.Error() != "gh: no pull requests found" {
			t.Errorf("%s: err = %v", what, err)
		}
	}

	root, _ = fakeGH(t, `{"id":"PR_1","number":7,"baseRefName":"--upload-pack=x","headRefOid":"`+strings.Repeat("a", 40)+`"}`)
	if _, err := View(root, 7); err == nil || !dicttest.In(msg.Of(err).String(), dict.Dict.DiffBadPR) {
		t.Errorf("err = %v", err)
	}
}
