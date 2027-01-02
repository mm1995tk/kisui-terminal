package prhost

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/prdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/system/extcmd"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/system/regular"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// The viewed marks of the files of a pull request, for a host that does not
// keep them (GitLab has no API for them). The editor keeps them in the
// user's state directory, one file for each pull request, so they are on
// this computer only and nobody else sees them.

// viewedStore is where the viewed marks of one pull request are kept. An
// empty file name keeps nothing (there is no state directory).
type viewedStore struct{ file string }

// viewedMark is what a file was when it was marked viewed: the head commit
// of the pull request and, when that commit was in the repository, the
// content of the file there (its blob). The mark holds while either is the
// same, so a file that changes in a later commit is no longer viewed, as on
// GitHub, and one that does not change stays viewed.
type viewedMark struct {
	Head string `json:"head"`
	Blob string `json:"blob,omitempty"`
}

// viewedFile is the content of the file of a store.
type viewedFile struct {
	URL   string                `json:"url"` // the pull request, for a person who reads the file
	Files map[string]viewedMark `json:"files"`
}

// viewedStoreOf is the store of pr, named by its URL (which has the server,
// the project and the number).
func viewedStoreOf(pr *prdata.Info) viewedStore {
	prSettings.Lock()
	dir := prSettings.stateDir
	prSettings.Unlock()
	if dir == "" || pr.URL == "" {
		return viewedStore{file: ""}
	}
	return viewedStore{file: filepath.Join(dir, "pr-viewed", fmt.Sprintf("%x.json", sha256.Sum256([]byte(pr.URL))))}
}

func (s viewedStore) read() viewedFile {
	var f viewedFile
	if s.file == "" {
		return f
	}
	if data, err := regular.ReadFile(s.file); err == nil {
		// a file that cannot be read as one is as no file
		if json.Unmarshal(data, &f) != nil {
			f = viewedFile{URL: "", Files: nil}
		}
	}
	return f
}

// markOf is what path is in the head commit of pr now.
func markOf(root string, pr *prdata.Info, path string) viewedMark {
	blob := ""
	// --end-of-options: the path is not read as an option
	if out, err := extcmd.Run(root, nil, "git", "rev-parse", "--verify", "--quiet", "--end-of-options", pr.HeadRefOid+":"+path); err == nil {
		blob = strings.TrimSpace(string(out))
	}
	return viewedMark{Head: pr.HeadRefOid, Blob: blob}
}

// load returns the files of pr whose mark still holds.
func (s viewedStore) load(root string, pr *prdata.Info) map[string]bool {
	viewed := map[string]bool{}
	for path, was := range s.read().Files {
		if was.Head == pr.HeadRefOid {
			viewed[path] = true
		} else if was.Blob != "" && markOf(root, pr, path).Blob == was.Blob {
			viewed[path] = true
		}
	}
	return viewed
}

// set marks path of pr as viewed, or takes the mark away.
func (s viewedStore) set(root string, pr *prdata.Info, path string, viewed bool) error {
	if s.file == "" {
		return msg.Err(dict.Dict.ReviewViewedNoState)
	}
	f := s.read()
	if f.Files == nil {
		f.Files = map[string]viewedMark{}
	}
	f.URL = pr.URL
	if viewed {
		f.Files[path] = markOf(root, pr, path)
	} else {
		delete(f.Files, path)
	}
	data, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.file), 0o700); err != nil {
		return err
	}
	// written whole and then put in place, so a reader never sees half of it
	tmp, err := os.CreateTemp(filepath.Dir(s.file), ".viewed-*")
	if err != nil {
		return err
	}
	_, err = tmp.Write(data)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(tmp.Name(), s.file)
	}
	if err != nil {
		os.Remove(tmp.Name())
	}
	return err
}
