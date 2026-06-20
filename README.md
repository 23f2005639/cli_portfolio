# CLI Portfolio Server

A terminal-based portfolio server accessible over SSH. Visitors connect via `ssh` and are greeted with a rotating 3D ASCII torus intro screen, then dropped into an interactive TUI with tabbed navigation, animated slime mascot, and live GitHub project data.

Built with Go using the [Charm](https://charm.sh) stack: Wish (SSH server), Bubble Tea (TUI framework), and Lip Gloss (styling).

---

## Features

- **SSH-accessible portfolio** -- anyone with a terminal can visit by running `ssh -p 2222 your-server`
- **Animated intro screen** -- a spinning ASCII donut rendered in real time with a centered welcome box
- **Tabbed navigation** -- About Me, Projects, Experience, Contact, and an interactive AI/ML Quiz
- **Live GitHub integration** -- projects are fetched from the GitHub API at startup with full language/tech stack data
- **Animated slime mascot** -- a pixel-art companion that bounces around the sidebar
- **Guestbook** -- visitors can leave messages stored in a local SQLite database
- **Catppuccin Mocha theme** -- dark background with a curated color palette throughout
- **Dockerized** -- single-command deployment with persistent data volume

---

## Project Structure

```
.
├── main.go                 # SSH server setup, GitHub API fetching
├── Dockerfile              # Multi-stage build (Go builder + Alpine runner)
├── docker-compose.yml      # One-command deployment config
├── go.mod / go.sum         # Go module dependencies
├── db/
│   └── guestbook.go        # SQLite guestbook schema and queries
├── tui/
│   ├── model.go            # Bubble Tea model, keybindings, tab state machine
│   ├── sections.go         # All tab renderers (About, Projects, Experience, Contact, Quiz, Intro)
│   └── slime.go            # Animated slime mascot logic and rendering
└── data/                   # Runtime volume (SQLite DB + SSH host key, gitignored)
```

---

## Quick Start

### Prerequisites

- Docker and Docker Compose (recommended), or
- Go 1.23+ installed locally

### Run with Docker (recommended)

```bash
git clone https://github.com/23f2005639/cli_portfolio.git
cd cli_portfolio
docker compose up -d --build
```

Then connect from any terminal:

```bash
ssh -p 2222 localhost
```

### Run locally without Docker

```bash
git clone https://github.com/23f2005639/cli_portfolio.git
cd cli_portfolio
go run .
```

The server starts on port 2222 by default. Connect with `ssh -p 2222 localhost`.

---

## Deployment

The Docker container exposes port 2222. For a public-facing deployment:

1. Deploy to any VPS (DigitalOcean, AWS, Azure, Hetzner, etc.)
2. Map port 22 or 2222 on the host to the container:

```yaml
# docker-compose.yml
ports:
  - "22:2222"    # If this is the only SSH on the host
  - "2222:2222"  # If host port 22 is used for management
```

3. The `data/` volume persists the SQLite guestbook and SSH host key across restarts.

---

## Navigation

Once connected, press ENTER to dismiss the intro screen.

| Key           | Action                               |
|---------------|--------------------------------------|
| TAB           | Cycle through sidebar tabs           |
| 1-5           | Jump to a specific tab               |
| UP / DOWN     | Navigate within a tab (projects, quiz)|
| j / k         | Vim-style up/down                    |
| ENTER         | Select / submit                      |
| w             | Write a guestbook entry              |
| o             | Open project link (where supported)  |
| r             | Restart quiz                         |
| q / ctrl+c    | Quit                                 |

---

## Customization Guide

See [CUSTOMIZE.md](CUSTOMIZE.md) for a complete guide on forking this project and making it your own portfolio. That file is also designed to be used as instructions for AI coding agents.

---

## Tech Stack

| Component        | Technology                                               |
|------------------|----------------------------------------------------------|
| Language         | Go 1.23+                                                 |
| SSH Server       | [Wish](https://github.com/charmbracelet/wish)            |
| TUI Framework    | [Bubble Tea](https://github.com/charmbracelet/bubbletea) |
| Styling          | [Lip Gloss](https://github.com/charmbracelet/lipgloss)   |
| Database         | SQLite via modernc.org/sqlite (pure Go, no CGO)          |
| Container        | Docker with multi-stage Alpine build                     |
| Theme            | Catppuccin Mocha                                         |

---

## License

This project is open source. Fork it, customize it, and deploy your own SSH portfolio.
