package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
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
	myName      string
	friendName  string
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
			return m, tea.Batch(waitForMessage(m.reader), frame(m.game.delay()))
		}
		return m, waitForMessage(m.reader)
	case frameMsg:
		if m.game.on {
			m.game.step()
			g := m.game
			fmt.Fprintf(m.conn, "\x00BALL|%d %d %d %d %d %d %d\n", g.bx, g.by, g.p1, g.p2, g.score1, g.score2, g.wait)
			return m, frame(m.game.delay())
		}
	case tickMsg:
		fmt.Fprintf(m.conn, "\x00PING|%d\n", time.Now().UnixNano())
		return m, tick()
	case disconnectedMsg:
		m.messages = append(m.messages, "-- disconnected --")
		m.game.on = false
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
					return m, frame(m.game.delay())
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
	s := m.chatView()
	if m.game.on {
		s = boxStyle.Render(m.drawGame())
	}
	v := tea.NewView(s)
	v.AltScreen = true
	return v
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
	name := ""
	fmt.Print("your name (one word): ")
	fmt.Scanln(&name)
	if name == "" {
		name = os.Args[1]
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
	fmt.Fprintln(conn, "\x00NAME|"+name)
	if _, err := tea.NewProgram(model{conn: conn, reader: bufio.NewReader(conn), isHost: os.Args[1] == "host", myName: name, friendName: "friend"}).Run(); err != nil {
		fmt.Println("error:", err)
		os.Exit(1)
	}
}
