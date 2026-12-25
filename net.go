package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"time"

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
		done := make(chan struct{})
		go announce(done)
		defer close(done)
		return ln.Accept()
	}

	if addr == "" {
		found, err := find()
		if err != nil {
			return nil, err
		}
		addr = found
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

func announce(done chan struct{}) {
	c, err := net.Dial("udp4", "255.255.255.255:9001")
	if err != nil {
		return
	}
	defer c.Close()
	for {
		select {
		case <-done:
			return
		case <-time.After(time.Second):
			c.Write([]byte("lanchat"))
		}
	}
}

func find() (string, error) {
	pc, err := net.ListenPacket("udp4", ":9001")
	if err != nil {
		return "", err
	}
	defer pc.Close()
	pc.SetReadDeadline(time.Now().Add(10 * time.Second))
	buf := make([]byte, 64)
	for {
		n, from, err := pc.ReadFrom(buf)
		if err != nil {
			return "", err
		}
		if string(buf[:n]) == "lanchat" {
			return from.(*net.UDPAddr).IP.String(), nil
		}
	}
}
