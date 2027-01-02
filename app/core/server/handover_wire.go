package server

// 引き継ぎの socketpair の上の読み書き（1 通は 4 バイトの長さ + JSON。fd は SCM_RIGHTS）。

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net"
)

func writeFrame(c net.Conn, m handoverMsg) error {
	b, err := json.Marshal(m)
	if err != nil {
		return err
	}
	var n [4]byte
	binary.BigEndian.PutUint32(n[:], uint32(len(b)))
	if _, err := c.Write(n[:]); err != nil {
		return err
	}
	_, err = c.Write(b)
	return err
}

func readFrame(c net.Conn, m *handoverMsg) error {
	var n [4]byte
	if _, err := io.ReadFull(c, n[:]); err != nil {
		return err
	}
	size := binary.BigEndian.Uint32(n[:])
	if size > maxHandoverFrame {
		return fmt.Errorf("handover message too large: %d", size)
	}
	b := make([]byte, size)
	if _, err := io.ReadFull(c, b); err != nil {
		return err
	}
	return json.Unmarshal(b, m)
}
