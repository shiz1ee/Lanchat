package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
)

type model struct {
	messages    []string
	input       string
	conn        net.Conn
	reader      *bufio.Reader
	lastTyped   time.Time
	typingUntil time.Time
	ping        time.Duration
	game        game
	isHost      bool
}

func (m model) Init() tea.Cmd {
	return tea.Batch(waitForMessage(m.reader), tick())
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case incomingMsg:
		wasOn := m.game.on
		m.handleLine(string(msg))
		if m.isHost && !wasOn && m.game.on {
			return m, tea.Batch(waitForMessage(m.reader), frame())
		}
		return m, waitForMessage(m.reader)
	case frameMsg:
		if m.game.on {
			m.game.step()
			g := m.game
			fmt.Fprintf(m.conn, "\x00BALL|%d %d %d %d %d %d\n", g.bx, g.by, g.p1, g.p2, g.score1, g.score2)
			return m, frame()
		}
	case tickMsg:
		fmt.Fprintf(m.conn, "\x00PING|%d\n", time.Now().UnixNano())
	case disconnectedMsg:
		m.messages = append(m.messages, "-- disconnected --")
	case tea.KeyPressMsg:
		if m.game.on {
			return m.gameKey(msg.String())
		}
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "enter":
			if m.input == "/pong" {
				m.input = ""
				m.game = newGame()
				fmt.Fprintln(m.conn, "\x00GAME")
				if m.isHost {
					return m, frame()
				}
				return m, nil
			}
			if m.input != "" {
				fmt.Fprintln(m.conn, m.input)
				m.messages = append(m.messages, "you: "+m.input)
				m.input = ""
			}
		case "backspace":
			r := []rune(m.input)
			if len(r) > 0 {
				m.input = string(r[:len(r)-1])
			}
		default:
			m.input += msg.Text

			if msg.Text != "" && time.Since(m.lastTyped) > time.Second {
				fmt.Fprintln(m.conn, "\x00TYPING")
				m.lastTyped = time.Now()
			}
		}
	}
	return m, nil
}

func (m model) View() tea.View {
	if m.game.on {
		return tea.NewView(m.drawGame())
	}
	s := fmt.Sprintf("ping: %s\n\n", m.ping.Round(time.Microsecond))
	s += strings.Join(m.messages, "\n")
	if time.Now().Before(m.typingUntil) {
		s += "\nfriend is typing..."
	}
	s += "\n\n> " + m.input
	return tea.NewView(s)
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("use: go run . host OR go run . join")
		return
	}
	addr := ""
	if len(os.Args) > 2 {
		addr = os.Args[2]
	}
	conn, err := connect(os.Args[1], addr)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	conn, err = secure(conn, os.Args[1] == "host")
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	defer conn.Close()
	if _, err := tea.NewProgram(model{conn: conn, reader: bufio.NewReader(conn), isHost: os.Args[1] == "host"}).Run(); err != nil {
		fmt.Println("error:", err)
		os.Exit(1)
	}
}
