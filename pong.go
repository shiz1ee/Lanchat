package main

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
)

const width, height, paddle = 40, 15, 4

type game struct {
	on                     bool
	bx, by, dx, dy         int
	p1, p2, score1, score2 int
	wait                   int
}

type frameMsg struct{}

func frame() tea.Cmd {
	return tea.Tick(80*time.Millisecond, func(time.Time) tea.Msg { return frameMsg{} })
}

func newGame() game {
	return game{on: true, bx: width / 2, by: height / 2, dx: 1, dy: 1, p1: 5, p2: 5}
}

func (g *game) step() {
	if g.wait > 0 {
		g.wait--
		return
	}
	g.bx += g.dx
	g.by += g.dy
	if g.by <= 0 || g.by >= height-1 {
		g.dy = -g.dy
	}
	hit := func(p int) bool { return g.by >= p && g.by < p+paddle }
	if g.bx == 1 && hit(g.p1) {
		g.dx = 1
	}
	if g.bx == width-2 && hit(g.p2) {
		g.dx = -1
	}
	if g.bx <= 0 {
		g.score2++
		g.bx, g.by, g.dx = width/2, height/2, 1
		g.wait = 12 // about 1 second
	}
	if g.bx >= width-1 {
		g.score1++
		g.bx, g.by, g.dx = width/2, height/2, -1
		g.wait = 12
	}
}

func (m model) gameKey(key string) (tea.Model, tea.Cmd) {
	move := 0
	switch key {
	case "ctrl+c":
		return m, tea.Quit
	case "esc":
		m.game.on = false
		fmt.Fprintln(m.conn, "\x00QUIT")
	case "up":
		move = -1
	case "down":
		move = 1
	}
	if m.isHost {
		m.game.p1 = max(0, min(height-paddle, m.game.p1+move))
	} else {
		m.game.p2 = max(0, min(height-paddle, m.game.p2+move))
		fmt.Fprintf(m.conn, "\x00PAD|%d\n", m.game.p2)
	}
	return m, nil
}

func (m model) drawGame() string {
	g := m.game
	s := fmt.Sprintf("host %d : %d friend   (esc to leave)\n", g.score1, g.score2)
	s += strings.Repeat("-", width) + "\n"
	for y := 0; y < height; y++ {
		row := []rune(strings.Repeat(" ", width))
		if y >= g.p1 && y < g.p1+paddle {
			row[0] = '█'
		}
		if y >= g.p2 && y < g.p2+paddle {
			row[width-1] = '█'
		}
		if y == g.by {
			row[g.bx] = '●'
		}
		s += string(row) + "\n"
	}
	return s + strings.Repeat("_", width)
}
