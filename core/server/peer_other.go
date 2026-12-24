//go:build !linux && !darwin

package server

import "errors"

// socketPeerPID は、unix ソケット fd の相手（つないだプロセス）の pid。
func socketPeerPID(int) (int, error) { return 0, errors.ErrUnsupported }
