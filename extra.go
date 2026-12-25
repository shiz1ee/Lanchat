package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
)

type tickMsg time.Time

func tick() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (m *model) handleLine(line string) { // * lets it change the model
	if line == "\x00TYPING" {
		m.typingUntil = time.Now().Add(2 * time.Second)
	} else if sent, ok := strings.CutPrefix(line, "\x00PING|"); ok {
		fmt.Fprintln(m.conn, "\x00PONG|"+sent) // bounce it back
	} else if sent, ok := strings.CutPrefix(line, "\x00PONG|"); ok {
		n, err := strconv.ParseInt(sent, 10, 64)
		if err == nil {
			m.ping = time.Since(time.Unix(0, n)) // round trip
		}
	} else {
		m.typingUntil = time.Time{}
		m.messages = append(m.messages, "friend: "+line)
	}
}
