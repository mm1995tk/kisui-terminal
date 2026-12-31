package state

import "github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/ops/configuring"

// folderTrust is the trust of the folder with what follows from the answers about it.
func (a *State) folderTrust() configuring.FolderTrust {
	return configuring.NewFolderTrust(
		&a.trust, a.configuration(), a.servers(), a.search, a.explorer, &a.desk, &a.pulls, &a.status, a.root,
	)
}
