package tui

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Focus represents which panel currently has keyboard focus
type Focus int

const (
	FocusSidebar Focus = iota
	FocusContent
)

type TickMsg time.Time

// Model represents the main Bubble Tea state
type Model struct {
	// DB
	dbConn *sql.DB

	// Navigation & Layout
	activeTab     int
	focus         Focus
	selectedProj  int
	width         int
	height        int

	// SSH Session Details
	sshUser      string
	sshIP        string
	sshKeyFinger string
	resolvedName string

	// Animated Pet
	slime *Slime

	// Quiz State
	quizActiveQ     int
	quizSelectedOpt int
	quizScore       int
	quizIsFinished  bool
	quizSubmitted   bool
	quizFeedback    string

	// Intro Screen State
	showIntro   bool
	introAngleA float64
	introAngleB float64
	introTicks  int
	tickCount   int
}

const (
	tabAbout = iota
	tabProjects
	tabExperience
	tabContact
	tabQuiz
)

var tabNames = []string{
	"1. About Me",
	"2. Projects",
	"3. Experience",
	"4. Contact",
	"5. AI/ML Quiz",
}

// NewModel creates an initial state
func NewModel(dbConn *sql.DB, user, ip, keyFinger, githubUser string) Model {
	return Model{
		dbConn:       dbConn,
		activeTab:    tabAbout,
		focus:        FocusSidebar,
		selectedProj: 0,
		sshUser:      user,
		sshIP:        ip,
		sshKeyFinger: keyFinger,
		resolvedName: githubUser,
		slime:        NewSlime(),
		showIntro:    true,
		introAngleA:  0.0,
		introAngleB:  0.0,
		introTicks:   0,
		tickCount:    0,
	}
}

// Init initializes the bubble tea loop, starting the animation tick
func (m Model) Init() tea.Cmd {
	return tea.Batch(
		tickCmd(),
	)
}

func tickCmd() tea.Cmd {
	return tea.Tick(time.Millisecond*100, func(t time.Time) tea.Msg {
		return TickMsg(t)
	})
}

// Update handles message updates
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		if m.showIntro {
			if msg.String() == "q" || msg.String() == "ctrl+c" {
				return m, tea.Quit
			}
			if msg.String() == "enter" {
				m.showIntro = false
				return m, tea.ClearScreen
			}
			return m, nil
		}

		// Normal navigation mode
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit

		// Direct Tab Access (1-5 keys)
		case "1":
			m.activeTab = tabAbout
			m.slime.SetState(StateCurious, "Glop! A slime's guide to Shreyas!")
		case "2":
			m.activeTab = tabProjects
			m.slime.SetState(StateIdle, "Wiggle! Look at these sweet repos!")
		case "3":
			m.activeTab = tabExperience
			m.slime.SetState(StateCurious, "Squish! Quite a solid recipe of experience!")
		case "4":
			m.activeTab = tabContact
			m.slime.SetState(StateHappy, "Sticky! Let's get in touch!")
		case "5":
			m.activeTab = tabQuiz
			m.slime.SetState(StateCurious, "Test your brain dough! Bouncing with questions!")

		// Tab navigation
		case "tab":
			if m.focus == FocusSidebar {
				m.focus = FocusContent
			} else {
				m.focus = FocusSidebar
			}

		// Navigation keys
		case "up", "k":
			if m.focus == FocusSidebar {
				m.activeTab = (m.activeTab - 1 + len(tabNames)) % len(tabNames)
				m.triggerTabReaction()
			} else if m.activeTab == tabProjects {
				m.selectedProj = (m.selectedProj - 1 + len(ProjectsList)) % len(ProjectsList)
			} else if m.activeTab == tabQuiz && !m.quizIsFinished && !m.quizSubmitted {
				m.quizSelectedOpt = (m.quizSelectedOpt - 1 + len(QuizQuestions[m.quizActiveQ].Options)) % len(QuizQuestions[m.quizActiveQ].Options)
			}
		case "down", "j":
			if m.focus == FocusSidebar {
				m.activeTab = (m.activeTab + 1) % len(tabNames)
				m.triggerTabReaction()
			} else if m.activeTab == tabProjects {
				m.selectedProj = (m.selectedProj + 1) % len(ProjectsList)
			} else if m.activeTab == tabQuiz && !m.quizIsFinished && !m.quizSubmitted {
				m.quizSelectedOpt = (m.quizSelectedOpt + 1) % len(QuizQuestions[m.quizActiveQ].Options)
			}

		case "enter":
			if m.activeTab == tabProjects && m.focus == FocusContent {
				// React on project visit trigger
				proj := ProjectsList[m.selectedProj]
				m.slime.SetState(StateHappy, fmt.Sprintf("Bouncing over to %s!", proj.Title))
			} else if m.activeTab == tabQuiz && m.focus == FocusContent {
				if m.quizIsFinished {
					m.restartQuiz()
				} else if m.quizSubmitted {
					m.quizActiveQ++
					m.quizSubmitted = false
					m.quizSelectedOpt = 0
					if m.quizActiveQ >= len(QuizQuestions) {
						m.quizIsFinished = true
						m.slime.SetState(StateHappy, "Slime victory! You completed the quiz!")
					} else {
						m.slime.SetState(StateCurious, fmt.Sprintf("Question %d! Stay bouncy!", m.quizActiveQ+1))
					}
				} else {
					// Validate answer
					q := QuizQuestions[m.quizActiveQ]
					if m.quizSelectedOpt == q.Correct {
						m.quizScore++
						m.quizFeedback = lipgloss.NewStyle().Foreground(Green).Bold(true).Render("✅ CORRECT!")
						m.slime.SetState(StateHappy, "Wiggle! Correct!")
					} else {
						correctText := q.Options[q.Correct]
						m.quizFeedback = fmt.Sprintf(
							"%s\nCorrect answer: %s",
							lipgloss.NewStyle().Foreground(Pink).Bold(true).Render("❌ INCORRECT!"),
							lipgloss.NewStyle().Foreground(Yellow).Render(correctText),
						)
						m.slime.SetState(StateCurious, "Splat! Not quite right!")
					}
					m.quizSubmitted = true
				}
			}
		case "r", "R":
			if m.activeTab == tabQuiz && m.focus == FocusContent {
				m.restartQuiz()
			}
		}

	case TickMsg:
		m.tickCount++
		if m.showIntro {
			m.introAngleA += 0.08
			m.introAngleB += 0.03
		} else {
			m.slime.UpdateTick()
			if m.tickCount%5 == 0 {
				m.slime.Update()
				// Sleep check: if user is idle, slime goes to sleep
				if m.slime.TicksLeft == 0 && m.slime.State != StateSleeping {
					m.slime.State = StateIdle
				}
			}
		}
		return m, tickCmd()

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	}

	return m, tea.Batch(cmds...)
}

func (m *Model) triggerTabReaction() {
	switch m.activeTab {
	case tabAbout:
		m.slime.SetState(StateCurious, "Glop! A slime's guide to Shreyas!")
	case tabProjects:
		m.slime.SetState(StateIdle, "Wiggle! Look at these sweet repos!")
	case tabExperience:
		m.slime.SetState(StateCurious, "Squish! Quite a solid recipe of experience!")
	case tabContact:
		m.slime.SetState(StateHappy, "Sticky! Let's get in touch!")
	case tabQuiz:
		m.slime.SetState(StateCurious, "Test your brain dough! Bouncing with questions!")
	}
}

func (m *Model) restartQuiz() {
	m.quizActiveQ = 0
	m.quizSelectedOpt = 0
	m.quizScore = 0
	m.quizIsFinished = false
	m.quizSubmitted = false
	m.quizFeedback = ""
	m.slime.SetState(StateIdle, "Let's bounce this quiz again!")
}

// View renders the TUI layout
func (m Model) View() string {
	if m.width < 60 || m.height < 15 {
		return "Terminal too small. Please enlarge your terminal window."
	}

	if m.showIntro {
		return RenderIntro(m.width, m.height, m.introAngleA, m.introAngleB)
	}

	// Sidebar block
	sidebarBuilder := strings.Builder{}
	sidebarTitle := lipgloss.NewStyle().
		Foreground(MochaCrust).
		Background(Pink).
		Padding(0, 1).
		Bold(true).
		MarginBottom(1).
		Render("🐾 PORTFOLIO")
	sidebarBuilder.WriteString(sidebarTitle + "\n\n")

	for i, name := range tabNames {
		style := lipgloss.NewStyle().PaddingLeft(1).Width(28).Background(MochaBase)
		if i == m.activeTab {
			if m.focus == FocusSidebar {
				style = style.Foreground(MochaCrust).Background(Lavender).Bold(true)
			} else {
				style = style.Foreground(Mauve).Bold(true).Border(lipgloss.NormalBorder(), false, false, false, true).BorderForeground(Mauve).PaddingLeft(0).Width(28)
			}
		} else {
			style = style.Foreground(MochaSubtext)
		}
		sidebarBuilder.WriteString(style.Render(name) + "\n")
	}

	sidebarBuilder.WriteString("\n")

	// Render slime in sidebar
	slimeStyle := lipgloss.NewStyle().Foreground(Yellow).Background(MochaBase)
	bubbleStyle := lipgloss.NewStyle().
		Foreground(MochaText).
		Background(MochaBase).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(Mauve).
		Width(24)
	
	sidebarBuilder.WriteString(m.slime.Render(slimeStyle, bubbleStyle))

	sidebarBox := lipgloss.NewStyle().
		Background(MochaBase).
		Foreground(MochaText).
		Padding(1, 2).
		Width(34).
		Height(m.height - 7)

	// Content block
	var contentStr string
	contentWidth := m.width - 40 // sidebar is 34, plus spacing
	if contentWidth < 30 {
		contentWidth = 30
	}

	switch m.activeTab {
	case tabAbout:
		contentStr = RenderAboutMe(contentWidth - 6)
	case tabProjects:
		contentStr = RenderProjects(m.selectedProj, contentWidth - 6)
	case tabExperience:
		contentStr = RenderExperience(contentWidth - 6)
	case tabContact:
		contentStr = RenderContact(contentWidth - 6)
	case tabQuiz:
		contentStr = RenderQuiz(m.quizActiveQ, m.quizSelectedOpt, m.quizScore, m.quizIsFinished, m.quizSubmitted, m.quizFeedback, contentWidth - 6)
	}

	contentBox := lipgloss.NewStyle().
		Background(MochaBase).
		Foreground(MochaText).
		Padding(1, 3).
		Width(contentWidth).
		Height(m.height - 7)

	// Combine horizontal panels and wrap in one app box
	innerLayout := lipgloss.JoinHorizontal(
		lipgloss.Top,
		sidebarBox.Render(sidebarBuilder.String()),
		lipgloss.NewStyle().Foreground(MochaOverlay).Render("│\n"+strings.Repeat("│\n", m.height-9)),
		contentBox.Render(contentStr),
	)

	appBox := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(m.contentBorderColor()).
		Background(MochaBase).
		Width(m.width - 2). // slight margin from terminal edge
		Render(innerLayout)

	// Post-process to prevent background color bleed/reset
	renderedAppBox := strings.ReplaceAll(appBox, "\x1b[0m", "\x1b[0m\x1b[48;2;30;30;46m")
	renderedAppBox = strings.ReplaceAll(renderedAppBox, "\x1b[m", "\x1b[m\x1b[48;2;30;30;46m") + "\x1b[0m"

	// Add footer helper
	footerStyle := lipgloss.NewStyle().
		Background(MochaCrust).
		Foreground(MochaSubtext).
		Italic(true).
		Padding(0, 2).
		Width(m.width)

	footerText := "Navigate Sidebar: [Arrows Up/Down / J/K]  •  Switch Focus: [Tab]  •  Direct Tabs: [1-5]  •  Quit: [Q]"
	if m.activeTab == tabQuiz && m.focus == FocusContent {
		footerText = "Navigate Quiz: [Arrows Up/Down]  •  Select/Next: [Enter]  •  Restart Quiz: [R]  •  Sidebar: [Tab]"
	}
	footer := footerStyle.Render(footerText)

	// Connect SSH Session info at the header
	headerStyle := lipgloss.NewStyle().
		Background(MochaCrust).
		Foreground(MochaText).
		Padding(0, 2).
		Width(m.width)

	headerText := "🐱 SSH TERMINAL PORTFOLIO"
	sshInfoText := fmt.Sprintf("CONNECTED: %s@%s | KEY: %s", m.sshUser, m.sshIP, truncateFingerprint(m.sshKeyFinger))
	
	spaceCount := m.width - len(headerText) - len(sshInfoText) - 4
	if spaceCount < 0 {
		spaceCount = 2
	}
	
	header := headerStyle.Render(fmt.Sprintf("%s%s%s", 
		lipgloss.NewStyle().Foreground(Green).Background(MochaCrust).Bold(true).Render(headerText),
		strings.Repeat(" ", spaceCount),
		lipgloss.NewStyle().Foreground(Sapphire).Background(MochaCrust).Render(sshInfoText),
	))

	// wrap layout inside appBox
	return header + "\n" + lipgloss.NewStyle().PaddingLeft(1).Render(renderedAppBox) + "\n" + footer
}

func (m Model) contentBorderColor() lipgloss.Color {
	if m.focus == FocusContent {
		return Mauve
	}
	return MochaOverlay
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func truncateFingerprint(fp string) string {
	if len(fp) <= 18 {
		return fp
	}
	if strings.HasPrefix(fp, "SHA256:") {
		return fp[:15] + "..."
	}
	return fp[:18] + "..."
}
