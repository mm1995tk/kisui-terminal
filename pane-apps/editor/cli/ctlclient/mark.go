package ctlclient

import (
	"path/filepath"
	"strings"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
)

// markRequest is the request of "shj mark" with args (after "mark"):
// add <path> <line> <text>, list, or clear [path]. A relative path is from
// the current directory, as in "shj point". ok is false when args are not
// one of those forms.
func markRequest(args []string) (req core.CtlRequest, ok bool, err error) {
	if len(args) == 0 {
		return core.CtlRequest{
			Cmd:   "",
			Op:    "",
			Path:  "",
			Line:  "",
			Text:  "",
			Stops: nil,
		}, false, nil
	}
	req = core.CtlRequest{
		Cmd:   "mark",
		Op:    args[0],
		Path:  "",
		Line:  "",
		Text:  "",
		Stops: nil,
	}
	switch args[0] {
	case "add":
		if len(args) < 4 {
			return core.CtlRequest{
				Cmd:   "",
				Op:    "",
				Path:  "",
				Line:  "",
				Text:  "",
				Stops: nil,
			}, false, nil
		}
		if req.Path, err = filepath.Abs(args[1]); err != nil {
			return core.CtlRequest{
				Cmd:   "",
				Op:    "",
				Path:  "",
				Line:  "",
				Text:  "",
				Stops: nil,
			}, false, err
		}
		req.Line, req.Text = args[2], strings.Join(args[3:], " ")
	case "list":
		if len(args) != 1 {
			return core.CtlRequest{
				Cmd:   "",
				Op:    "",
				Path:  "",
				Line:  "",
				Text:  "",
				Stops: nil,
			}, false, nil
		}
	case "clear":
		if len(args) > 2 {
			return core.CtlRequest{
				Cmd:   "",
				Op:    "",
				Path:  "",
				Line:  "",
				Text:  "",
				Stops: nil,
			}, false, nil
		}
		if len(args) == 2 {
			if req.Path, err = filepath.Abs(args[1]); err != nil {
				return core.CtlRequest{
					Cmd:   "",
					Op:    "",
					Path:  "",
					Line:  "",
					Text:  "",
					Stops: nil,
				}, false, err
			}
		}
	default:
		return core.CtlRequest{
			Cmd:   "",
			Op:    "",
			Path:  "",
			Line:  "",
			Text:  "",
			Stops: nil,
		}, false, nil
	}
	return req, true, nil
}
