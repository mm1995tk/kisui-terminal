package markdown

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/cells"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/picture"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// The pictures of a preview: mermaid code blocks, which an external command
// (`mermaid-command` in config.toml) draws as PNG files, and local images that
// have a line of their own.

const mermaidDelay = 300 * time.Millisecond

// Job is a mermaid diagram or an image of the preview being loaded, or the
// result.
type Job struct {
	done bool
	Err  msg.Msg
	Img  *picture.View

	// Stamp is the size and modification time of an image file when it was
	// last read; a change makes it read again.
	Stamp fileStamp
}

// newJob is a job just begun.
func newJob() *Job {
	job := Job{
		done:  false,
		Err:   msg.S(""),
		Img:   nil,
		Stamp: fileStamp{size: 0, mod: time.Time{}},
	}
	return &job
}

// fileStamp tells whether a file changed. The zero value is a missing file.
type fileStamp struct {
	size int64
	mod  time.Time
}

func statStamp(path string) fileStamp {
	st, err := os.Stat(path)
	if err != nil {
		return fileStamp{size: 0, mod: time.Time{}}
	}
	return fileStamp{size: st.Size(), mod: st.ModTime()}
}

// Diagram is a mermaid diagram: its source Code, cached under Key.
type Diagram struct{ Key, Code string }

// DiagramDone is a drawn mermaid diagram, or Err.
type DiagramDone struct {
	key string
	png string
	Err error
}

// ImageDone is an image of a preview, loaded from Path.
type ImageDone struct {
	Path  string
	Stamp fileStamp
	Img   *picture.View
}

// DiagramsIn returns the source of every mermaid fence in a document.
// It runs the renderer itself so the blocks found are exactly those the
// preview asks to draw.
func DiagramsIn(text string) []string {
	blocks, _ := sources(text)
	return blocks
}

// sources returns the mermaid fences and the sources of the images shown on
// their own line, as the preview finds them.
func sources(text string) (blocks, images []string) {
	render(text, 80, Opts{
		Mermaid: func(code string, _ int) *Media {
			blocks = append(blocks, code)
			return nil
		},
		Image: func(_, src string, _ int) *Media {
			images = append(images, src)
			return nil
		},
		Wrapped:     nil,
		Exact:       nil,
		FrontMatter: false,
		DetailsOpen: nil,
		DetailsHint: nil,
		DetailsName: "",
		seq:         nil,
		lex:         nil,
	}, uncolored)
	return blocks, images
}

// imagePath resolves an image source against the Markdown file that names
// it. It returns "" for sources that are not local files.
func imagePath(mdPath, src string) string {
	if src == "" || strings.Contains(src, "://") || strings.HasPrefix(src, "data:") || strings.HasPrefix(src, "#") {
		return ""
	}
	if u, err := url.PathUnescape(src); err == nil {
		src = u
	}
	if filepath.IsAbs(src) {
		return src
	}
	return filepath.Join(filepath.Dir(mdPath), src)
}

// DiagramKey is the cache key of the diagram code, drawn by command.
func DiagramKey(command, code string) string {
	sum := sha1.Sum([]byte(command + "\x00" + code))
	return hex.EncodeToString(sum[:])
}

func mermaidCacheDir() string {
	d, err := os.UserCacheDir()
	if err != nil {
		d = os.TempDir()
	}
	return filepath.Join(d, "shijimi", "mermaid")
}

// SyncDiagrams starts drawing those of the mermaid diagrams on screen (blocks)
// that are not drawn yet.
func (s *State) SyncDiagrams(command string, blocks []string) []Outcome {
	if len(blocks) == 0 {
		return nil
	}
	if s.mermaid == nil {
		s.mermaid = map[string]*Job{}
	}
	var outs []Outcome
	for _, code := range blocks {
		key := DiagramKey(command, code)
		if _, ok := s.mermaid[key]; ok {
			continue
		}
		job := newJob()
		s.mermaid[key] = job
		png := filepath.Join(mermaidCacheDir(), key+".png")
		// one that cannot be read (cut short, or too large) is drawn again
		if img := picture.Load(png); img.Err == nil {
			job.done, job.Img = true, img
			continue
		}
		if strings.TrimSpace(command) == "" {
			job.done, job.Err = true, msg.T(dict.Dict.PreviewNoMermaid)
			continue
		}
		outs = append(outs, Wait{After: mermaidDelay, Diagram: Diagram{Key: key, Code: code}})
	}
	return outs
}

// Due has the diagram d drawn by command, unless it is no longer among those on
// screen (blocks): the person kept typing, or went to another tab.
func (s *State) Due(d Diagram, command string, blocks []string) []Outcome {
	wanted := false
	for _, code := range blocks {
		if DiagramKey(command, code) == d.Key {
			wanted = true
		}
	}
	if !wanted {
		delete(s.mermaid, d.Key)
		return nil
	}
	return []Outcome{Draw{diagram: d, command: command}}
}

// Run draws the diagram with the command. It touches nothing of the previews,
// so it may run on any goroutine.
func (d Draw) Run() DiagramDone {
	key := d.diagram.Key
	failed := func(err error) DiagramDone { return DiagramDone{key: key, Err: err, png: ""} }
	dir := mermaidCacheDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return failed(err)
	}
	in := filepath.Join(dir, key+".mmd")
	out := filepath.Join(dir, key+".png")
	if err := os.WriteFile(in, []byte(d.diagram.Code), 0o644); err != nil {
		return failed(err)
	}
	defer os.Remove(in)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	line := strings.NewReplacer("{in}", ShellQuote(in), "{out}", ShellQuote(out)).Replace(d.command)
	if b, err := exec.CommandContext(ctx, "sh", "-c", line).CombinedOutput(); err != nil {
		why := strings.TrimSpace(string(b))
		if why == "" {
			why = err.Error()
		}
		os.Remove(out)
		return failed(fmt.Errorf("%s", strings.SplitN(why, "\n", 2)[0]))
	}
	return DiagramDone{key: key, png: out, Err: nil}
}

// ShellQuote is s quoted for sh.
func ShellQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

// Drawn keeps a drawn diagram for the preview, unless it was dropped meanwhile.
func (s *State) Drawn(d DiagramDone) {
	job := s.mermaid[d.key]
	if job == nil {
		return
	}
	job.done = true
	s.gen++
	if d.Err != nil {
		job.Err = msg.Of(d.Err)
		return
	}
	job.Img = picture.Load(d.png)
	if job.Img.Err != nil {
		job.Err = msg.Of(job.Img.Err)
		job.Img = nil
	}
}

// SyncImages starts loading the images of the visible preview, that of the file
// mdPath with the image sources srcs, and loads an image again when its file
// changed. Decoding runs off the main loop, so a large image does not stall
// typing. Images no longer in the preview are freed.
func (s *State) SyncImages(mdPath string, srcs []string) []Outcome {
	wanted := map[string]bool{}
	var outs []Outcome
	for _, src := range srcs {
		path := imagePath(mdPath, src)
		if path == "" || wanted[path] {
			continue
		}
		wanted[path] = true
		stamp := statStamp(path)
		job, ok := s.images[path]
		if ok && job.Stamp == stamp {
			continue
		}
		if !ok {
			if s.images == nil {
				s.images = map[string]*Job{}
			}
			job = newJob()
			s.images[path] = job
		}
		// a job being read again keeps showing the old result until the new one arrives
		job.Stamp = stamp
		outs = append(outs, Load{path: path, stamp: stamp})
	}
	for path, job := range s.images {
		if !wanted[path] {
			if job.Img != nil {
				outs = append(outs, Closed{ID: job.Img.Id})
			}
			delete(s.images, path)
			// a preview drawn before (another tab's) still refers to the
			// freed image; draw it again so it says the image is loading
			s.gen++
		}
	}
	return outs
}

// Run reads the image. It touches nothing of the previews, so it may run on
// any goroutine.
func (l Load) Run() ImageDone {
	return ImageDone{Path: l.path, Stamp: l.stamp, Img: picture.Load(l.path)}
}

// Loaded keeps a loaded image for the preview, unless it was dropped or its
// file changed again while it was read.
func (s *State) Loaded(d ImageDone) []Outcome {
	job := s.images[d.Path]
	if job == nil || job.Stamp != d.Stamp {
		return nil
	}
	var outs []Outcome
	if job.Img != nil {
		outs = append(outs, Closed{ID: job.Img.Id})
	}
	job.done, job.Img, job.Err = true, nil, msg.S("")
	s.gen++
	if err := d.Img.Err; err != nil {
		// the path is shown already; keep only the reason
		if pe, ok := errors.AsType[*fs.PathError](err); ok {
			err = pe.Err
		}
		job.Err = msg.Of(err)
		return outs
	}
	job.Img = d.Img
	return outs
}

// blobMermaid, with the key of its source, is the Blob of a mermaid diagram.
// That of a local image is a picture.BlobFile.
const blobMermaid = "mermaid:"

// Image is the image that a Blob of the preview names, nil when it is
// gone.
func (s *State) Image(blob string) *picture.View {
	if path, ok := strings.CutPrefix(blob, picture.BlobFile); ok {
		if job := s.images[path]; job != nil {
			return job.Img
		}
	}
	if key, ok := strings.CutPrefix(blob, blobMermaid); ok {
		if job := s.mermaid[key]; job != nil {
			return job.Img
		}
	}
	return nil
}

// DiagramLines makes the rows of one mermaid diagram (or its placeholder) at
// width w: the Opts.Mermaid of a document whose diagrams are drawn.
func (s *State) DiagramLines(k Kit, code string, w int) *Media {
	source := func() ([]style.Line, []Copy) {
		return CodeBlockCopy(strings.Split(code, "\n"), "mermaid", w)
	}
	key := DiagramKey(k.Command, code)
	return s.mermaid[key].lines(blobMermaid+key, w, msg.T(dict.Dict.PreviewRendering), "mermaid: ", source)
}

// imageLines makes the rows of an image that has a line of its own in the
// preview of the Markdown file mdPath, the same way as a mermaid diagram: the
// Opts.Image of its document. Images that are not local files are left to be
// shown as text.
func (s *State) imageLines(_ Kit, mdPath string) func(alt, src string, w int) *Media {
	return func(alt, src string, w int) *Media {
		path := imagePath(mdPath, src)
		if path == "" {
			return nil
		}
		label := func() ([]style.Line, []Copy) {
			return []style.Line{Row(FitSpans(InlineFlat("🖼 "+alt, style.Span{
				Style:     style.StyleMdImage,
				Text:      "",
				Bg:        "",
				Bold:      false,
				Italic:    false,
				Underline: false,
				Strike:    false,
				Link:      "",
			}), w)...)}, nil
		}
		return s.images[path].lines(picture.BlobFile+path, w, msg.T(dict.Dict.PreviewLoadingImage), src+": ", label)
	}
}

// lines makes the rows of a mermaid diagram or an image (nil: not begun). When
// it is ready they are empty rows the image fills, named by blob. Until then,
// or when it failed, they are above (the source, or the image's alt text) with
// a line that says it is loading or what went wrong.
func (job *Job) lines(blob string, w int, loading msg.Msg, errPrefix string, above func() ([]style.Line, []Copy)) *Media {
	note := func(m msg.Msg, err bool) *Media {
		st := style.StyleLineNo
		if err {
			st = style.StyleError
		}
		lines, cp := above()
		if cp != nil {
			cp = append(cp, Copy{
				Skip:      false,
				From:      0,
				Exact:     false,
				To:        0,
				Cont:      false,
				Space:     false,
				Cells:     nil,
				CellSpace: nil,
			})
		}
		media := Media{
			Lines: append(lines, Row(style.Span{
				Text:      cells.Fit(" "+m.String(), w),
				Style:     st,
				Bg:        "",
				Bold:      false,
				Italic:    false,
				Underline: false,
				Strike:    false,
				Link:      "",
			})),
			Copy:  cp,
			Image: nil,
			Tight: false,
		}
		return &media
	}
	switch {
	case job == nil || !job.done:
		return note(loading, false)
	case !job.Err.IsZero() || job.Img == nil:
		return note(msg.Cat(errPrefix, job.Err), true)
	}
	b := job.Img.Img.Bounds()
	need := job.Img.RowsFor(w)
	rows := make([]style.Line, max(3, min(need, 28)))
	for i := range rows {
		rows[i] = Row()
	}
	imageRef := ImageRef{Blob: blob, Width: b.Dx(), Height: b.Dy()}
	media := Media{
		Lines: rows,
		Tight: need < 3,
		Image: &imageRef,
		Copy:  nil,
	}
	return &media
}
