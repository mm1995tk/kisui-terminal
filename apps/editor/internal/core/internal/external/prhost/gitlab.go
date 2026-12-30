package prhost

import (
	"context"
	"crypto/sha1"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/prdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/prline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/system/extcmd"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// GitLab as the host of pull requests: its merge requests.

// gitlabHost is GitLab (gitlab.com, or a server of one's own) as the host of
// the pull requests of the repository root is in. Everything goes through
// glab: `glab api` for the REST API and `glab mr checkout` for the checkout.
// glab holds the token, so the editor reads no token and sends none. The
// editor names the server and the project to both (glTarget): those of the
// remote origin, which the kind of host was taken from. glab runs only in
// a trusted folder (extcmd.ExtCommands).
//
// The ID of a Info is the numeric id of the project the merge request is
// in, and its Number the iid of the merge request. The ID of a Thread is
// the id of the discussion.
//
// What GitLab does not have as GitHub does:
//   - the viewed mark of a file is not in its API: the editor keeps it
//     (viewedStore).
//   - a review is not one object. The comments are made as draft notes and
//     published together; an approval is a call of its own; a request for
//     changes is the state of the reviewer, set when the drafts are published.
type gitlabHost struct{ root string }

// glabRun runs glab, made by command; tests replace it.
var glabRun = func(cmd *exec.Cmd, stdin []byte) ([]byte, error) { return extcmd.Output(cmd, stdin, "glab") }

// glServer is the server and the project of the remote origin of the
// folder, as glab is told them.
type glServer struct {
	// host is the host of the URL (an alias of an SSH host as ssh reads it;
	// with the port of an http(s) URL, as glab names such a server).
	host string
	// path is the path in the URL (group/sub/name), with the folder GitLab
	// is installed under when it is in one (an http(s) URL has it before the
	// project; the URL of ssh does not).
	path string
	ssh  bool
}

// glTarget is the server and the project of the remote origin of the folder.
func (h gitlabHost) glTarget() (glServer, error) {
	remote := originURL(h.root)
	host, path, ssh := remoteHost(remote), remoteProject(remote), sshRemote(remote)
	if host == "" || path == "" {
		return glServer{host: "", path: "", ssh: false}, msg.Err(dict.Dict.GitLabNoProject)
	}
	if ssh {
		if _, known := knownPRHosts[host]; !known {
			// a host the user named, which may be the alias of an SSH host
			host = sshHostName(host)
		}
		// the port of ssh is not the port of the API
	} else if u, err := url.Parse(remote); err == nil && u.Port() != "" {
		// glab keeps the login of a server with a port under host:port, and
		// sends the requests to that port
		if strings.Contains(host, ":") {
			host = "[" + host + "]"
		}
		host += ":" + u.Port()
	}
	return glServer{host: host, path: path, ssh: ssh}, nil
}

// subfolder is the folder the GitLab of the server is installed under
// (gitlab for https://example.com/gitlab/), as the user's settings of glab
// say, or "". gitlab.com is installed under none.
func (s glServer) subfolder() string {
	if _, known := knownPRHosts[s.host]; known {
		return ""
	}
	sub := strings.Trim(glabSubfolder(s.host), "/")
	if sub == "" {
		return ""
	}
	for p := range strings.SplitSeq(sub, "/") {
		if p == "." || p == ".." || !glProjectPart.MatchString(p) {
			return "" // not a path that is in a URL of the server
		}
	}
	return sub
}

// project is the path of the project on the server (group/sub/name): the
// path of the URL, without the folder GitLab is installed under.
func (s glServer) project() (string, error) {
	if s.ssh {
		return s.path, nil
	}
	return s.projectUnder(s.subfolder())
}

// projectUnder is project for a GitLab installed under the folder sub.
func (s glServer) projectUnder(sub string) (string, error) {
	rest, ok := strings.CutPrefix(s.path, sub+"/")
	if s.ssh || sub == "" || !ok {
		return s.path, nil
	}
	if !strings.Contains(rest, "/") {
		return "", msg.Err(dict.Dict.GitLabNoProject)
	}
	return rest, nil
}

// repoURL is the project as --repo of glab takes it: its URL on the server,
// with the folder GitLab is installed under, which glab takes off by its own
// setting as it does from the URL of a remote.
func (s glServer) repoURL() (string, error) {
	sub := s.subfolder()
	project, err := s.projectUnder(sub)
	if err != nil {
		return "", err
	}
	if sub != "" {
		project = sub + "/" + project
	}
	return "https://" + s.host + "/" + project, nil
}

// glabSubfolder is the folder the GitLab at host is installed under, from
// the user's settings of glab (subfolder, or the path of api_host as glab
// read it before it had subfolder), or "". glab runs outside the folder, so
// that the settings of the repository (.git/glab-cli) do not say it; tests
// replace it.
var glabSubfolder = func(host string) string {
	get := func(key string) string {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, "glab", "config", "get", "--host="+host, key)
		cmd.Dir = os.TempDir()
		out, err := cmd.Output()
		if err != nil {
			return ""
		}
		return strings.TrimSpace(string(out))
	}
	if sub := get("subfolder"); sub != "" {
		return sub
	}
	_, sub, _ := strings.Cut(get("api_host"), "/")
	return sub
}

// glNamed is glTarget for glab run with args. In a folder that is not
// trusted, what the table refuses is refused before anything (ssh -G) runs
// for it.
func (h gitlabHost) glNamed(args ...string) (glServer, error) {
	if extcmd.ModeAt(h.root) != extcmd.Off {
		if _, _, err := extcmd.RestrictedArgs("glab", args); err != nil {
			return glServer{host: "", path: "", ssh: false}, err
		}
	}
	return h.glTarget()
}

// glProjectPart is a part of the path of a project on GitLab.
var glProjectPart = regexp.MustCompile(`^[A-Za-z0-9_.][A-Za-z0-9_.-]*$`)

// remoteProject is the path of the project (group/sub/name) in the URL of a
// remote, without .git, or "" when the URL has none that GitLab could have.
func remoteProject(remote string) string {
	var path string
	if strings.Contains(remote, "://") {
		u, err := url.Parse(remote)
		if err != nil {
			return ""
		}
		// as it is in the URL: an escaped character is not one GitLab has
		path = u.EscapedPath()
	} else if at, rest, ok := strings.Cut(remote, ":"); ok && !strings.ContainsAny(at, `/\`) {
		path = rest
	}
	path = strings.TrimSuffix(strings.Trim(path, "/"), ".git")
	parts := strings.Split(path, "/")
	if len(parts) < 2 {
		return ""
	}
	for _, p := range parts {
		if p == "." || p == ".." || !glProjectPart.MatchString(p) {
			return ""
		}
	}
	return path
}

// sshRemote reports whether the URL of a remote is reached through ssh (the
// scp form, or ssh://).
func sshRemote(remote string) bool {
	scheme, _, ok := strings.Cut(remote, "://")
	if !ok {
		return true
	}
	switch strings.ToLower(scheme) {
	case "ssh", "git+ssh", "ssh+git":
		return true
	}
	return false
}

// sshHostName is the name of the host that ssh connects to for host, by the
// user's settings of ssh (ssh -G), or host when they say nothing; tests
// replace it.
var sshHostName = func(host string) string {
	if strings.HasPrefix(host, "-") {
		return host
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "ssh", "-G", "--", host).Output()
	if err != nil {
		return host
	}
	for line := range strings.SplitSeq(string(out), "\n") {
		if name, ok := strings.CutPrefix(line, "hostname "); ok {
			// read as the host of the scp form, to be checked as one
			if name = remoteHost(strings.TrimSpace(name) + ":"); name != "" {
				return name
			}
		}
	}
	return host
}

// api calls the REST API of GitLab through glab: endpoint is the path after
// /api/v4/ with its query. body, when not nil, is sent as JSON; the answer is
// decoded into out, when not nil.
func (h gitlabHost) api(method, endpoint string, body, out any) error {
	server, err := h.glNamed("api")
	if err != nil {
		return err
	}
	if rest, ok := strings.CutPrefix(endpoint, glProject); ok {
		project, err := server.project()
		if err != nil {
			return err
		}
		// the path of the project as one part of the endpoint
		endpoint = "projects/" + strings.ReplaceAll(project, "/", "%2F") + rest
	}
	args := []string{"api", "--hostname", server.host, "--method", method, endpoint}
	var stdin []byte
	if body != nil {
		stdin, _ = json.Marshal(body)
		args = append(args, "--header", "Content-Type: application/json", "--input", "-")
	}
	cmd, err := extcmd.Command(h.root, "glab", args...)
	if err != nil {
		return err
	}
	data, err := glabRun(cmd, stdin)
	if err != nil {
		if m := glMessage(data); m != "" {
			return fmt.Errorf("GitLab: %s", m)
		}
		return err
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal(data, out)
}

// glMessage is what GitLab says in the body of a failed request (its
// "message" or "error"), or "" when the body has none.
func glMessage(body []byte) string {
	var resp map[string]json.RawMessage
	if json.Unmarshal(body, &resp) != nil {
		return ""
	}
	for _, k := range []string{"message", "error"} {
		raw, ok := resp[k]
		if !ok {
			continue
		}
		var s string
		if json.Unmarshal(raw, &s) == nil {
			return firstLine(s)
		}
		// not a string: the reasons by field, as they are
		return string(raw)
	}
	return ""
}

// glPageSize is how many items a page of a list of GitLab has (its most).
const glPageSize = 100

// glPages reads every page of the list at endpoint (which has no query) and
// calls each with the items of a page.
func glPages[T any](h gitlabHost, endpoint string, each func([]T)) error {
	for page := 1; ; page++ {
		var items []T
		if err := h.api("GET", fmt.Sprintf("%s?per_page=%d&page=%d", endpoint, glPageSize, page), nil, &items); err != nil {
			return err
		}
		each(items)
		if len(items) < glPageSize {
			return nil
		}
	}
}

// glProject is the project of the folder at the start of an endpoint: api
// puts the path of the project of the remote origin there (glServer.project).
const glProject = "projects/{project}"

// glMR is a merge request as the API of GitLab gives it.
type glMR struct {
	IID          int    `json:"iid"`
	ProjectID    int64  `json:"project_id"`
	Title        string `json:"title"`
	WebURL       string `json:"web_url"`
	SHA          string `json:"sha"`
	SourceBranch string `json:"source_branch"`
	TargetBranch string `json:"target_branch"`
	State        string `json:"state"`
	Draft        bool   `json:"draft"`
	// work_in_progress is the name draft had before GitLab 14
	WorkInProgress bool `json:"work_in_progress"`
	Author         struct {
		Username string `json:"username"`
	} `json:"author"`
	DiffRefs *glDiffRefs `json:"diff_refs"`
}

// glDiffRefs are the commits the diff of a merge request is between.
type glDiffRefs struct {
	BaseSha  string `json:"base_sha"`
	StartSha string `json:"start_sha"`
	HeadSha  string `json:"head_sha"`
}

func (m glMR) summary() prdata.Summary {
	return prdata.Summary{
		Number:      m.IID,
		Title:       m.Title,
		HeadRefName: m.SourceBranch,
		IsDraft:     m.Draft || m.WorkInProgress,
		ID:          "",
		Author: struct {
			Login string "json:\"login\""
		}{Login: m.Author.Username},
	}
}

func (m glMR) head() string {
	if m.SHA == "" && m.DiffRefs != nil {
		return m.DiffRefs.HeadSha
	}
	return m.SHA
}

func (h gitlabHost) openMRs(query string) ([]prdata.Summary, error) {
	var mrs []glMR
	if err := h.api("GET", glProject+"/merge_requests?state=opened&per_page=100"+query, nil, &mrs); err != nil {
		return nil, err
	}
	prs := make([]prdata.Summary, 0, len(mrs))
	for _, m := range mrs {
		prs = append(prs, m.summary())
	}
	return prs, nil
}

func (h gitlabHost) listPRs() ([]prdata.Summary, error) { return h.openMRs("") }

func (h gitlabHost) branchPRs(branch string) ([]prdata.Summary, error) {
	// escaped, the name has no ":" for glab to read as a placeholder
	return h.openMRs("&source_branch=" + url.QueryEscape(branch))
}

func (h gitlabHost) viewPR(num int) (*prdata.Info, error) {
	if num <= 0 {
		out, err := extcmd.Run(h.root, nil, "git", "rev-parse", "--abbrev-ref", "HEAD")
		if err != nil {
			return nil, err
		}
		prs, err := h.branchPRs(strings.TrimSpace(string(out)))
		if err != nil {
			return nil, err
		}
		if len(prs) == 0 {
			return nil, msg.Err(dict.Dict.GitLabNoMR)
		}
		num = prs[0].Number
	}
	var m glMR
	if err := h.api("GET", fmt.Sprintf("%s/merge_requests/%d", glProject, num), nil, &m); err != nil {
		return nil, err
	}
	info := prdata.Info{
		Number:      m.IID,
		Title:       m.Title,
		URL:         m.WebURL,
		HeadRefOid:  m.head(),
		HeadRefName: m.SourceBranch,
		BaseRefName: m.TargetBranch,
		IsDraft:     m.Draft || m.WorkInProgress,
		Host:        prdata.GitLab,
		ID:          "",
		State:       "",
		Author: struct {
			Login string "json:\"login\""
		}{Login: ""},
	}
	pr := &info
	if m.ProjectID > 0 {
		pr.ID = strconv.FormatInt(m.ProjectID, 10)
	}
	switch m.State {
	case "merged":
		pr.State = "MERGED"
	case "closed":
		pr.State = "CLOSED"
	default: // opened, and locked (being merged)
		pr.State = "OPEN"
	}
	pr.Author.Login = m.Author.Username
	if !usablePR(pr) {
		return nil, msg.Err(dict.Dict.GitLabBadPR)
	}
	return pr, nil
}

func (h gitlabHost) checkoutPR(pr *prdata.Info) error {
	server, err := h.glNamed("mr", "checkout")
	if err != nil {
		return err
	}
	repo, err := server.repoURL()
	if err != nil {
		return err
	}
	// --repo: the merge request of origin, which the list showed, and not one
	// of the remote glab would choose (upstream before origin)
	cmd, err := extcmd.Command(h.root, "glab", "mr", "checkout", fmt.Sprint(pr.Number), "--repo", repo)
	if err != nil {
		return err
	}
	_, err = glabRun(cmd, nil)
	return err
}

// fetchPR fetches the ref GitLab keeps the head of every merge request at.
func (h gitlabHost) fetchPR(pr *prdata.Info) {
	extcmd.Run(h.root, nil, "git", "fetch", "--quiet", "origin", fmt.Sprintf("refs/merge-requests/%d/head", pr.Number), "refs/heads/"+pr.BaseRefName)
}

// mrPath is the endpoint of the merge request pr. Its parts go into the path
// glab is given, so they are numbers and nothing else.
func (h gitlabHost) mrPath(pr *prdata.Info) (string, error) {
	if id, err := strconv.ParseInt(pr.ID, 10, 64); err != nil || id <= 0 || pr.Number <= 0 {
		return "", msg.Err(dict.Dict.GitLabBadPR)
	}
	return fmt.Sprintf("projects/%s/merge_requests/%d", pr.ID, pr.Number), nil
}

// discussionPath is the endpoint of discussion id of pr. The id of a
// discussion is hexadecimal; any other is not put into the path.
func (h gitlabHost) discussionPath(pr *prdata.Info, id string) (string, error) {
	mr, err := h.mrPath(pr)
	if err != nil {
		return "", err
	}
	if id == "" || strings.Trim(id, "0123456789abcdef") != "" {
		return "", msg.Err(dict.Dict.GitLabBadPR)
	}
	return mr + "/discussions/" + id, nil
}

// glPosition is where on the diff a note of GitLab is.
type glPosition struct {
	HeadSha      string `json:"head_sha"`
	OldPath      string `json:"old_path"`
	NewPath      string `json:"new_path"`
	PositionType string `json:"position_type"`
	OldLine      *int   `json:"old_line"`
	NewLine      *int   `json:"new_line"`
	LineRange    *struct {
		Start *glRangeEnd `json:"start"`
	} `json:"line_range"`
}

type glRangeEnd struct {
	OldLine *int `json:"old_line"`
	NewLine *int `json:"new_line"`
}

type glDiscussion struct {
	ID    string `json:"id"`
	Notes []struct {
		Body      string    `json:"body"`
		System    bool      `json:"system"`
		CreatedAt time.Time `json:"created_at"`
		Author    struct {
			Username string `json:"username"`
		} `json:"author"`
		Resolvable bool        `json:"resolvable"`
		Resolved   bool        `json:"resolved"`
		Position   *glPosition `json:"position"`
	} `json:"notes"`
}

// thread is the discussion as a review thread, or nil when it is not on the
// diff (a comment on the merge request as a whole, or what GitLab itself
// wrote), as the review threads of GitHub do not have those either. head is
// the head commit of the merge request: a note on another commit is outdated.
func (d glDiscussion) thread(head string) *prdata.Thread {
	var pos *glPosition
	thread := prdata.Thread{
		ID:       d.ID,
		Lines:    prline.None(prline.Head),
		Path:     "",
		File:     false,
		Resolved: false,
		Outdated: false,
		Pending:  false,
		Comments: nil,
	}
	t := &thread
	resolvable, open := false, false
	for _, n := range d.Notes {
		if n.System {
			continue
		}
		if len(t.Comments) == 0 {
			pos = n.Position
		}
		if n.Resolvable {
			resolvable = true
			open = open || !n.Resolved
		}
		who := n.Author.Username
		if who == "" {
			who = "ghost"
		}
		t.Comments = append(t.Comments, prdata.Comment{Author: who, Body: n.Body, Created: n.CreatedAt})
	}
	if pos == nil {
		return nil
	}
	t.Resolved = resolvable && !open
	t.Path = pos.NewPath
	switch {
	case pos.PositionType == "file" || pos.PositionType == "image":
		t.File = true
	case pos.HeadSha != head:
		t.Outdated = true
	case pos.NewLine != nil:
		start := 0
		if r := pos.LineRange; r != nil && r.Start != nil && r.Start.NewLine != nil {
			start = *r.Start.NewLine
		}
		t.Lines = prline.Lines(prline.Head, start, *pos.NewLine)
	case pos.OldLine != nil:
		// a line the merge request removes. The path stays the new one, as
		// on GitHub: a thread is found by the path of its file in the diff
		start := 0
		if r := pos.LineRange; r != nil && r.Start != nil && r.Start.NewLine == nil && r.Start.OldLine != nil {
			start = *r.Start.OldLine
		}
		t.Lines = prline.Lines(prline.Base, start, *pos.OldLine)
	default:
		t.Outdated = true
	}
	if t.Path == "" {
		t.Path = pos.OldPath
	}
	return t
}

// loadReview reads every page of the discussions, and the viewed marks the
// editor keeps.
func (h gitlabHost) loadReview(pr *prdata.Info) (prdata.Review, error) {
	viewed := map[string]bool{}
	var threads []*prdata.Thread
	mr, err := h.mrPath(pr)
	if err != nil {
		return prdata.Review{Viewed: viewed, Threads: threads}, err
	}
	err = glPages(h, mr+"/discussions", func(ds []glDiscussion) {
		for _, disc := range ds {
			if t := disc.thread(pr.HeadRefOid); t != nil {
				threads = append(threads, t)
			}
		}
	})
	if err != nil {
		return prdata.Review{Viewed: viewed, Threads: threads}, err
	}
	viewed = viewedStoreOf(pr).load(h.root, pr)
	return prdata.Review{Viewed: viewed, Threads: threads}, nil
}

func (h gitlabHost) replyThread(pr *prdata.Info, id, body string) error {
	disc, err := h.discussionPath(pr, id)
	if err != nil {
		return err
	}
	return h.api("POST", disc+"/notes", map[string]any{"body": body}, nil)
}

func (h gitlabHost) resolveThread(pr *prdata.Info, id string, resolve bool) error {
	disc, err := h.discussionPath(pr, id)
	if err != nil {
		return err
	}
	return h.api("PUT", disc, map[string]any{"resolved": resolve}, nil)
}

// setViewed keeps the mark in the editor's own notes: GitLab has no API for
// it.
func (h gitlabHost) setViewed(pr *prdata.Info, path string, viewed bool) error {
	return viewedStoreOf(pr).set(h.root, pr, path, viewed)
}

// glRequestChanges is the first version of GitLab whose API sets the state
// of the reviewer when the drafts are published (reviewer_state of
// bulk_publish). An older one ignores it without a word.
var glRequestChanges = [2]int{19, 2}

// canRequestChanges reports whether the GitLab of the folder is new enough to
// take a request for changes, and its version. A version that cannot be read
// is taken as new enough: GitLab then decides.
func (h gitlabHost) canRequestChanges() (bool, string) {
	var v struct {
		Version string `json:"version"`
	}
	if err := h.api("GET", "version", nil, &v); err != nil {
		return true, ""
	}
	var major, minor int
	if n, _ := fmt.Sscanf(v.Version, "%d.%d", &major, &minor); n != 2 {
		return true, v.Version
	}
	return major > glRequestChanges[0] || major == glRequestChanges[0] && minor >= glRequestChanges[1], v.Version
}

// glFileDiff is the diff of one file of a merge request.
type glFileDiff struct {
	OldPath   string `json:"old_path"`
	NewPath   string `json:"new_path"`
	Diff      string `json:"diff"`
	Collapsed bool   `json:"collapsed"`
	TooLarge  bool   `json:"too_large"`
}

// submitReview makes the comments as draft notes (the body of the review is
// one without a place), approves when event is APPROVE, and publishes the
// drafts together, with the state of the reviewer when event is
// REQUEST_CHANGES. On any failure the drafts it made are deleted and its
// approval is taken back, so nothing half-sent stays on GitLab. When the
// review went out but GitLab did not make it a request for changes, the
// error is a SentBut.
func (h gitlabHost) submitReview(pr *prdata.Info, event, body string, threads []*prdata.Thread) error {
	mr, err := h.mrPath(pr)
	if err != nil {
		return err
	}
	refs, err := h.sendable(mr, pr, event)
	if err != nil {
		return err
	}
	var drafts []int64
	approved := false
	fail := func(err error) error {
		if approved {
			h.api("POST", mr+"/unapprove", nil, nil)
		}
		for _, id := range drafts {
			h.api("DELETE", fmt.Sprintf("%s/draft_notes/%d", mr, id), nil, nil)
		}
		return err
	}
	if drafts, err = h.makeDrafts(mr, refs, body, threads); err != nil {
		return fail(err)
	}
	if event == "APPROVE" {
		if approved, err = h.approve(mr, pr); err != nil {
			return fail(err)
		}
	}
	var publish any
	if event == "REQUEST_CHANGES" {
		publish = map[string]any{"reviewer_state": "requested_changes"}
	}
	if len(drafts) == 0 && publish == nil {
		return nil // an approval without a word
	}
	if err := h.api("POST", mr+"/draft_notes/bulk_publish", publish, nil); err != nil {
		return fail(err)
	}
	// GitLab answers the same when it does not take the request for changes
	// (it then sets "reviewed", or nothing): the comments are out all the
	// same, so this is said, not undone
	if event == "REQUEST_CHANGES" && !h.requestedChanges(mr) {
		sentBut := SentBut{Msg: msg.T1(dict.Dict.GitLabNotRequested, pr.URL)}
		return &sentBut
	}
	return nil
}

// requestedChanges reports whether GitLab now has the user as a reviewer who
// requested changes on the merge request at mr. What cannot be read is taken
// as not: the user is then told to look.
func (h gitlabHost) requestedChanges(mr string) bool {
	var me struct {
		ID int64 `json:"id"`
	}
	if err := h.api("GET", "user", nil, &me); err != nil || me.ID == 0 {
		return false
	}
	type reviewer struct {
		User struct {
			ID int64 `json:"id"`
		} `json:"user"`
		State string `json:"state"`
	}
	requested := false
	err := glPages(h, mr+"/reviewers", func(rs []reviewer) {
		for _, r := range rs {
			requested = requested || r.User.ID == me.ID && r.State == "requested_changes"
		}
	})
	return err == nil && requested
}

// sendable reports whether a review of pr (the merge request at mr) can be
// sent now, and gives the commits its diff is between on GitLab, which the
// places of the comments count in.
func (h gitlabHost) sendable(mr string, pr *prdata.Info, event string) (glDiffRefs, error) {
	if event == "REQUEST_CHANGES" {
		if ok, version := h.canRequestChanges(); !ok {
			return glDiffRefs{BaseSha: "", StartSha: "", HeadSha: ""}, msg.Err1(dict.Dict.GitLabNoRequest, version)
		}
	}
	// publishing publishes every draft of the user on the merge request: one
	// left over (from the web, or a send that could not clean up) would go
	// out with this review
	var left []json.RawMessage
	if err := h.api("GET", mr+"/draft_notes?per_page=1", nil, &left); err != nil {
		return glDiffRefs{BaseSha: "", StartSha: "", HeadSha: ""}, err
	}
	if len(left) > 0 {
		return glDiffRefs{BaseSha: "", StartSha: "", HeadSha: ""}, msg.Err1(dict.Dict.GitLabPendingDraft, pr.URL)
	}
	// the merge request moved on since it was read: the lines may not agree
	var now glMR
	if err := h.api("GET", mr, nil, &now); err != nil {
		return glDiffRefs{BaseSha: "", StartSha: "", HeadSha: ""}, err
	}
	refs := now.DiffRefs
	if refs == nil || now.head() != pr.HeadRefOid || refs.HeadSha != pr.HeadRefOid {
		return glDiffRefs{BaseSha: "", StartSha: "", HeadSha: ""}, msg.Err(dict.Dict.GitLabMoved)
	}
	return *refs, nil
}

// makeDrafts makes a draft note for each of threads, at its place on the
// diff between refs, and one without a place for body when there is one. It
// returns the ids of the drafts it made, also when it fails, so that the
// caller can delete them.
func (h gitlabHost) makeDrafts(mr string, refs glDiffRefs, body string, threads []*prdata.Thread) ([]int64, error) {
	var drafts []int64
	draft := func(note map[string]any) error {
		var made struct {
			ID int64 `json:"id"`
		}
		if err := h.api("POST", mr+"/draft_notes", note, &made); err != nil {
			return err
		}
		drafts = append(drafts, made.ID)
		return nil
	}
	var diffs map[string]glFileDiff
	for _, t := range threads {
		if diffs == nil {
			diffs = map[string]glFileDiff{}
			err := glPages(h, mr+"/diffs", func(fs []glFileDiff) {
				for _, f := range fs {
					diffs[f.NewPath] = f
				}
			})
			if err != nil {
				return drafts, err
			}
		}
		pos, err := h.position(refs, diffs, t)
		if err == nil {
			err = draft(map[string]any{"note": t.Comments[0].Body, "position": pos})
		}
		if err != nil {
			return drafts, fmt.Errorf("%s: %w", t.Path, err)
		}
	}
	if body != "" {
		if err := draft(map[string]any{"note": body}); err != nil {
			return drafts, err
		}
	}
	return drafts, nil
}

// approve approves pr (the merge request at mr) and reports whether it did:
// one who has approved stays so, as approving twice is an error.
func (h gitlabHost) approve(mr string, pr *prdata.Info) (bool, error) {
	var state struct {
		UserHasApproved bool `json:"user_has_approved"`
	}
	if err := h.api("GET", mr+"/approvals", nil, &state); err != nil {
		return false, err
	}
	if state.UserHasApproved {
		return false, nil
	}
	// with the commit: a merge request that moved on is not approved
	if err := h.api("POST", mr+"/approve", map[string]any{"sha": pr.HeadRefOid}, nil); err != nil {
		return false, err
	}
	return true, nil
}

// position is the place of the pending thread t on the diff of the merge
// request, as GitLab takes it: the commits of refs, the two paths of the
// file, and the line. GitLab names a line by both of its numbers, the old
// and the new: an added line has only the new one, a removed line only the
// old one, and an unchanged line needs both, so the number of the other side
// is read from the diff GitLab itself gives (diffs, by new path). A thread on
// an unchanged line of the base so goes to the same place as one on that
// line of the head.
func (h gitlabHost) position(refs glDiffRefs, diffs map[string]glFileDiff, t *prdata.Thread) (map[string]any, error) {
	f, ok := diffs[t.Path]
	if !ok {
		return nil, msg.Err(dict.Dict.GitLabNotInDiff)
	}
	pos := map[string]any{
		"base_sha": refs.BaseSha, "start_sha": refs.StartSha, "head_sha": refs.HeadSha,
		"old_path": f.OldPath, "new_path": f.NewPath,
	}
	if t.File {
		pos["position_type"] = "file"
		return pos, nil
	}
	pos["position_type"] = "text"
	text := f.Diff
	if text == "" && (f.Collapsed || f.TooLarge) {
		// GitLab left the diff of a large file out: git makes the same one
		out, err := extcmd.Run(h.root, nil, "git", "diff", "--no-color", "-U3", refs.BaseSha, refs.HeadSha, "--", f.NewPath)
		if err != nil {
			return nil, err
		}
		text = string(out)
	}
	side := t.Lines.Side()
	first, last, ok := t.Lines.On(side)
	if !ok {
		return nil, msg.Err(dict.Dict.GitLabNotInDiff)
	}
	end := glLineOf(text, side, last)
	if !end.removed {
		pos["new_line"] = end.new
	}
	if !end.added {
		pos["old_line"] = end.old
	}
	if !t.Lines.Single() {
		start := glLineOf(text, side, first)
		pos["line_range"] = map[string]any{"start": start.rangeEnd(f.NewPath), "end": end.rangeEnd(f.NewPath)}
	}
	return pos, nil
}

// glLine is a line of a diff, as GitLab names it: by its number on both
// sides.
type glLine struct {
	// new and old are the numbers of the line on the new and the old side.
	// An added line has no old number and a removed line no new one: there
	// it is where that side stands at the line, which the line code of
	// GitLab has.
	new, old       int
	added, removed bool
}

// rangeEnd is the line as one end of a range of lines of file path: its
// line code is <SHA-1 of the path>_<old>_<new>.
func (l glLine) rangeEnd(path string) map[string]any {
	end := map[string]any{
		"line_code": fmt.Sprintf("%x_%d_%d", sha1.Sum([]byte(path)), l.old, l.new),
		"new_line":  l.new,
	}
	switch {
	case l.added:
		end["type"] = "new"
	case l.removed:
		end["type"] = "old"
		end["old_line"] = l.old
		delete(end, "new_line")
	default:
		end["old_line"] = l.old
	}
	return end
}

// glLineOf finds line (1-based) of side in the unified diff of one file. A
// line outside the hunks is unchanged: its number on the other side follows
// from the hunks before it. The numbers of a hunk start as its header says, as
// GitLab counts them (a new file starts at old line 0).
func glLineOf(text string, side prline.Side, line int) glLine {
	base := side == prline.Base
	oldNo, newNo := 1, 1 // the next line of each side
	in := false          // past the first hunk header: before it are the headers of the file
	for l := range strings.SplitSeq(text, "\n") {
		if strings.HasPrefix(l, "@@") {
			o, n, ok := hunkStart(l)
			if !ok {
				continue
			}
			if (base && line < o) || (!base && line < n) {
				break // between the hunks
			}
			oldNo, newNo, in = o, n, true
			continue
		}
		if !in || l == "" {
			continue
		}
		switch l[0] {
		case '+':
			if !base && newNo == line {
				return glLine{
					new:     line,
					old:     oldNo,
					added:   true,
					removed: false,
				}
			}
			newNo++
		case '-':
			if base && oldNo == line {
				return glLine{
					new:     newNo,
					old:     line,
					removed: true,
					added:   false,
				}
			}
			oldNo++
		case '\\': // "\ No newline at end of file"
		default:
			if (base && oldNo == line) || (!base && newNo == line) {
				return glLine{
					new:     newNo,
					old:     oldNo,
					added:   false,
					removed: false,
				}
			}
			oldNo++
			newNo++
		}
	}
	if base {
		return glLine{
			new:     newNo + line - oldNo,
			old:     line,
			added:   false,
			removed: false,
		}
	}
	return glLine{
		new:     line,
		old:     oldNo + line - newNo,
		added:   false,
		removed: false,
	}
}

// hunkStart reads the first line of each side from a hunk header,
// "@@ -old[,count] +new[,count] @@".
func hunkStart(header string) (oldNo, newNo int, ok bool) {
	fields := strings.Fields(header)
	if len(fields) < 3 || !strings.HasPrefix(fields[1], "-") || !strings.HasPrefix(fields[2], "+") {
		return 0, 0, false
	}
	o, _, _ := strings.Cut(fields[1][1:], ",")
	n, _, _ := strings.Cut(fields[2][1:], ",")
	oldNo, err1 := strconv.Atoi(o)
	newNo, err2 := strconv.Atoi(n)
	return oldNo, newNo, err1 == nil && err2 == nil
}

// StubGlab makes glab run as run does, for the tests of prhost and of core.
// It returns what puts the real one back.
func StubGlab(run func(cmd *exec.Cmd, stdin []byte) ([]byte, error)) (restore func()) {
	old := glabRun
	glabRun = run
	return func() { glabRun = old }
}
