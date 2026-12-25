package main

import (
	"net"
	"time"

	tea "charm.land/bubbletea/v2"
)

type reconnectedMsg struct {
	conn net.Conn
	code string
}

func reconnect(isHost bool, addr string) tea.Cmd {
	return func() tea.Msg {
		mode := "join"
		if isHost {
			mode = "host"
		}
		for {
			conn, err := connect(mode, addr)
			if err == nil {
				sc, code, err := secure(conn, isHost)
				if err == nil {
					return reconnectedMsg{sc, code}
				}
				conn.Close()
			}
			time.Sleep(2 * time.Second)
		}
	}
}
