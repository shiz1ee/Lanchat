package main

import (
	"encoding/base64"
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
	} else if line == "\x00GAME" {
		m.game = newGame()
	} else if line == "\x00QUIT" {
		m.game.on = false
	} else if y, ok := strings.CutPrefix(line, "\x00PAD|"); ok {
		fmt.Sscan(y, &m.game.p2)
	} else if s, ok := strings.CutPrefix(line, "\x00BALL|"); ok {
		var hostView int
		g := &m.game
		if g.on {
			fmt.Sscan(s, &g.bx, &g.by, &g.p1, &hostView, &g.score1, &g.score2, &g.wait)
		}
	} else if n, ok := strings.CutPrefix(line, "\x00NAME|"); ok {
		m.friendName = n
	} else if data, ok := strings.CutPrefix(line, "\x00IMG|"); ok {
		art, err := base64.StdEncoding.DecodeString(data)
		if err == nil {
			m.messages = append(m.messages, m.friendName+" sent:\n"+string(art))
		}
	} else {
		m.typingUntil = time.Time{}
		m.messages = append(m.messages, "friend: "+line)
	}
}
