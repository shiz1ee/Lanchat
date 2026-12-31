package main

import (
	"bufio"
	"encoding/base64"
	"fmt"
	"net"
	"os"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
)

type blinkMsg struct{}

func blinkTick() tea.Cmd {
	return tea.Tick(500*time.Millisecond, func(time.Time) tea.Msg { return blinkMsg{} })
}

func cursorChar(on bool) string {
	if on {
		return "█"
	}
	return " "
}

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
	blink       bool
	joinAddr    string
	offline     bool
	height      int
}

func (m model) Init() tea.Cmd {
	return tea.Batch(waitForMessage(m.reader), tick(), blinkTick())
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case incomingMsg:
		m.conn.SetReadDeadline(time.Now().Add(5 * time.Second))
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
	case blinkMsg:
		m.blink = !m.blink
		return m, blinkTick()
	case tickMsg:
		fmt.Fprintf(m.conn, "\x00PING|%d\n", time.Now().UnixNano())
		return m, tick()
	case disconnectedMsg:
		m.conn.Close()
		m.offline = true
		m.game.on = false
		m.messages = append(m.messages, "-- disconnected, reconnecting... --")
		return m, reconnect(m.isHost, m.joinAddr)
	case reconnectedMsg:
		m.conn, m.offline = msg.conn, false
		m.reader = bufio.NewReader(msg.conn)
		fmt.Fprintln(m.conn, "\x00NAME|"+m.myName)
		m.messages = append(m.messages, "-- reconnected, safely code: "+msg.code+" --")
		return m, waitForMessage(m.reader)
	case tea.PasteMsg:
		m.input += msg.Content
	case tea.WindowSizeMsg:
		m.height = msg.Height
	case tea.KeyPressMsg:
		if m.game.on {
			return m.gameKey(msg.String())
		}
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "enter":
			if path, ok := strings.CutPrefix(m.input, "/img "); ok && !m.offline {
				m.input = ""
				art, err := toASCII(strings.Trim(path, `"`))
				if err != nil {
					m.messages = append(m.messages, "-- can't open image --")
					return m, nil
				}
				fmt.Fprintln(m.conn, "\x00IMG|"+base64.StdEncoding.EncodeToString([]byte(art)))
				m.messages = append(m.messages, "you sent:\n"+art)
				return m, nil
			}
			if m.input == "/theme" {
				m.input = ""
				m.messages = append(m.messages, "-- theme: "+nextTheme()+" --")
				return m, nil
			}
			if m.input == "/pong" && !m.offline {
				m.input = ""
				m.game = newGame()
				fmt.Fprintln(m.conn, "\x00GAME")
				if m.isHost {
					return m, frame(m.game.delay())
				}
				return m, nil
			}
			if m.input != "" && !m.offline {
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

func pause(text string) {
	fmt.Println(text)
	bufio.NewReader(os.Stdin).ReadString('\n')
}

func main() {
	res, err := tea.NewProgram(menu{}).Run()
	if err != nil {
		pause("error: " + err.Error())
		return
	}
	choice := res.(menu)
	if !choice.done {
		return
	}
	mode, name := choice.mode(), choice.name
	if name == "" {
		name = mode
	}
	if mode == "host" {
		fmt.Println("waiting for a friend...")
	}
	conn, err := connect(mode, choice.addr)
	if err != nil {
		pause("error: " + err.Error())
		return
	}
	conn, code, err := secure(conn, mode == "host")
	if err != nil {
		pause("error: " + err.Error())
		return
	}
	defer conn.Close()
	pause("safety code: " + code + "\ncompare it, then press Enter")
	fmt.Fprintln(conn, "\x00NAME|"+name)
	m := model{conn: conn, reader: bufio.NewReader(conn), isHost: mode == "host", myName: name, friendName: "friend", joinAddr: choice.addr}
	m.messages = append(m.messages, "-- safety code: "+code+" (must match your friend's) --")
	if _, err := tea.NewProgram(m).Run(); err != nil {
		pause("error: " + err.Error())
	}
}
