# LANchat

A terminal chat app for two people on the same Wi-Fi, made with Go and bubble Tea.

## Features
- Encrypted chat (TLS) with a safety code
- Auto-discovery and auto-reconnect
- Typing indicator and ping
- two-player ping pong game
- ASCII image sharing 
- Colour themes

## Screenshots
![start menu](screenshots/menu.png)
![chat](screenshots/chat.png)
![pong](screenshots/pong.png)

## Run it. Download `lanchat.exe` from Releases and open it on both computers.
One hosts, other joins. Check that the safety codes match.

Or from source: `go run .`

## Commands
| Command | Action |
|---|---|
| `/pong` | Play pong (up/down to move, `r` rematch, `esc` leave) |
| `/img <path>` | send a PNG or JPG as ASCII art |
| `/theme` | Change colors |
| `ctrl+c` | Quit |

