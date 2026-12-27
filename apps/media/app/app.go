// Package app is the App of videos, images and PDFs as kisui-terminal takes it
// in: what "kisui serve" does for it.
//
// It is for cmd/kisui, the one program of kisui-terminal that knows its Apps,
// to import.
package app

import (
	"github.com/mm1995tk/kisui-terminal/apps/media/core/backend"
	"github.com/mm1995tk/kisui-terminal/core/apphost"
)

// Backend is the part that runs in "kisui serve": which files the App shows in
// a pane, and the reading of them for the window.
func Backend() *apphost.Spec {
	spec := backend.Spec()
	return &spec
}
