package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"

	tea "charm.land/bubbletea/v2"
)

func connect(mode, addr string) (net.Conn, error) {
	if mode == "host" {
		ln, err := net.Listen("tcp", ":9000")
		if err != nil {
			return nil, err
		}
		defer ln.Close()
		fmt.Println("waiting for friend...")
		return ln.Accept()
	}
	return net.Dial("tcp", addr+":9000")
}

type incomingMsg string
type disconnectedMsg struct{}

func waitForMessage(r *bufio.Reader) tea.Cmd {
	return func() tea.Msg {
		line, err := r.ReadString('\n')
		if err != nil {
			return disconnectedMsg{}
		}
		return incomingMsg(strings.TrimSpace(line))
	}
}
