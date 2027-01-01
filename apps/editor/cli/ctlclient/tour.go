package ctlclient

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// stdin is where "shj tour -" reads the tour.
var stdin io.Reader = os.Stdin

// tourStop is a stop as the agent writes it: line is "35", "35-37" or the
// number 35.
type tourStop struct {
	Path string          `json:"path"`
	Line json.RawMessage `json:"line"`
	Text string          `json:"text"`
}

// readTour reads the tour in the file name ("-" is standard input): a JSON
// array of {"path", "line", "text"}. A relative path is from the current
// directory, as in "shj point".
func readTour(name string) ([]core.TourStop, error) {
	var data []byte
	var err error
	if name == "-" {
		data, err = io.ReadAll(stdin)
	} else {
		// not support/regular: the user names the file, and it may be a pipe ("shj tour <(...)")
		data, err = os.ReadFile(name) //nolint:forbidigo // see above
	}
	if err != nil {
		return nil, err
	}
	var in []tourStop
	if err := json.Unmarshal(data, &in); err != nil {
		return nil, core.MsgErr1(dict.Dict.ControlTourBadJSON, err.Error())
	}
	out := make([]core.TourStop, 0, len(in))
	for _, s := range in {
		abs, err := filepath.Abs(s.Path)
		if s.Path == "" || err != nil {
			return nil, core.MsgErr1(dict.Dict.ControlTourBadJSON, fmt.Sprintf("path %q", s.Path))
		}
		out = append(out, core.TourStop{Path: abs, Line: tourLine(s.Line), Text: s.Text})
	}
	return out, nil
}

// tourLine is the lines of a stop as "point" takes them: a JSON string is its
// contents, anything else is passed on as written (a number as its digits),
// for the editor to answer when it is not a line.
func tourLine(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	return strings.TrimSpace(string(raw))
}
