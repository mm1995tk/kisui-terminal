// Package coretest hands the tests of the packages above core (ui/tui) what
// they need of core/internal, which Go does not let them import. Only test
// files may import it (a test in core checks it).
package coretest

import "github.com/mm1995tk/shijimi-editor/core/internal/prhost"

// SyncWith is how the local HEAD of root stands against commit oid
// (prhost.SyncWith).
func SyncWith(root, oid string) prhost.Sync { return prhost.SyncWith(root, oid) }
