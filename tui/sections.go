package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"ssh-portfolio/db"
)

// Style definitions
var (
	// Colors (Catppuccin Mocha Palette)
	MochaBase    = lipgloss.Color("#1e1e2e")
	MochaMantle  = lipgloss.Color("#181825")
	MochaCrust   = lipgloss.Color("#11111b")
	MochaText    = lipgloss.Color("#cdd6f4")
	MochaSubtext = lipgloss.Color("#a6adc8")
	MochaOverlay = lipgloss.Color("#585b70")
	
	Lavender     = lipgloss.Color("#b4befe")
	Mauve        = lipgloss.Color("#cba6f7")
	Sapphire     = lipgloss.Color("#74c7ec")
	Blue         = lipgloss.Color("#89b4fa")
	Green        = lipgloss.Color("#a6e3a1")
	Yellow       = lipgloss.Color("#f9e2af")
	Pink         = lipgloss.Color("#f5c2e7")

	// Base Styles
	HeaderStyle = lipgloss.NewStyle().
			Foreground(Lavender).
			Bold(true).
			MarginBottom(1)

	TitleStyle = lipgloss.NewStyle().
			Foreground(Mauve).
			Bold(true)

	SkillBadgeStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#11111b")).
			Background(Blue).
			Padding(0, 1).
			MarginRight(1).
			MarginBottom(1)

	CardStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(MochaOverlay).
			Padding(1, 2).
			MarginBottom(1)

	SelectedCardStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(Green).
				Padding(1, 2).
				MarginBottom(1)

	TimelineYearStyle = lipgloss.NewStyle().
				Foreground(Yellow).
				Bold(true).
				Width(10)

	TimelineRoleStyle = lipgloss.NewStyle().
				Foreground(MochaText).
				Bold(true)

	TimelineCompanyStyle = lipgloss.NewStyle().
				Foreground(Sapphire).
				Italic(true)
)

// RenderAboutMe renders the About Me section
func RenderAboutMe(width int) string {
	doc := strings.Builder{}

	doc.WriteString(HeaderStyle.Render("👋 ABOUT ME") + "\n\n")
	doc.WriteString("Hi! I'm a passionate Software Engineer building high-performance systems and beautiful interactive experiences.\n")
	doc.WriteString("I love exploring terminal user interfaces (TUIs), retro computing, low-level systems, and DevOps.\n\n")

	doc.WriteString(TitleStyle.Render("🛠️ TECH STACK") + "\n\n")

	// Group skills
	languages := []string{"Go", "Python", "TypeScript", "JavaScript", "C++", "SQL"}
	frameworks := []string{"React", "Next.js", "Bubble Tea", "Express", "FastAPI"}
	devops := []string{"Docker", "Kubernetes", "AWS", "Azure", "GitHub Actions", "Linux"}

	doc.WriteString("Languages:  ")
	for _, lang := range languages {
		doc.WriteString(SkillBadgeStyle.Copy().Background(Mauve).Render(lang) + " ")
	}
	doc.WriteString("\n\n")

	doc.WriteString("Frameworks: ")
	for _, fw := range frameworks {
		doc.WriteString(SkillBadgeStyle.Copy().Background(Blue).Render(fw) + " ")
	}
	doc.WriteString("\n\n")

	doc.WriteString("DevOps:     ")
	for _, tool := range devops {
		doc.WriteString(SkillBadgeStyle.Copy().Background(Green).Foreground(lipgloss.Color("#000000")).Render(tool) + " ")
	}
	doc.WriteString("\n\n")

	doc.WriteString(TitleStyle.Render("🌱 CURRENT INTERESTS") + "\n")
	doc.WriteString("• Building secure, lightweight terminal utilities served over SSH.\n")
	doc.WriteString("• Containerizing legacy services and migrating them to Kubernetes.\n")
	doc.WriteString("• Fine-tuning AI developer agents and automate workflows.\n")

	return doc.String()
}

// Project represents a portfolio project
type Project struct {
	Title string
	Desc  string
	Tech  []string
	Link  string
}

var ProjectsList = []Project{
	{
		Title: "SSH Terminal Portfolio",
		Desc:  "You are looking at it! A high-performance SSH-accessible developer portfolio with animations and an interactive guestbook.",
		Tech:  []string{"Go", "Wish", "Bubble Tea", "Lip Gloss", "SQLite"},
		Link:  "github.com/shreyas/ssh-portfolio",
	},
	{
		Title: "Distributed Task Scheduler",
		Desc:  "A lightweight, highly resilient task scheduler in Go that guarantees at-least-once task execution across distributed nodes.",
		Tech:  []string{"Go", "gRPC", "Redis", "Protobuf"},
		Link:  "github.com/shreyas/dist-scheduler",
	},
	{
		Title: "Retro CLI Game Suite",
		Desc:  "A collection of classic arcade games (Snake, Tetris, Pong) built to run natively in any modern virtual terminal emulator.",
		Tech:  []string{"Python", "Curses", "Asyncio"},
		Link:  "github.com/shreyas/cli-games",
	},
}

// RenderProjects renders the projects list, highlighting the selected project
func RenderProjects(selectedIndex int, width int) string {
	doc := strings.Builder{}

	doc.WriteString(HeaderStyle.Render("📂 PROJECTS") + "\n")
	doc.WriteString("Use UP/DOWN arrows to navigate projects and press ENTER to visit their links.\n\n")

	for i, proj := range ProjectsList {
		var techBadges []string
		for _, t := range proj.Tech {
			techBadges = append(techBadges, SkillBadgeStyle.Copy().Background(lipgloss.Color("#444444")).Render(t))
		}
		techStr := strings.Join(techBadges, " ")

		cardContent := fmt.Sprintf(
			"%s\n%s\n\n%s\n%s",
			TitleStyle.Copy().Foreground(Blue).Render(proj.Title),
			proj.Desc,
			techStr,
			lipgloss.NewStyle().Foreground(MochaSubtext).Render("🔗 "+proj.Link),
		)

		if i == selectedIndex {
			doc.WriteString(SelectedCardStyle.Render(cardContent) + "\n")
		} else {
			doc.WriteString(CardStyle.Render(cardContent) + "\n")
		}
	}

	return doc.String()
}

// Job represents a timeline work entry
type Job struct {
	Year    string
	Role    string
	Company string
	Desc    []string
}

var WorkExperience = []Job{
	{
		Year:    "2024 - PRES",
		Role:    "Senior Software Engineer",
		Company: "Antigravity Solutions",
		Desc: []string{
			"Architected cloud-native microservices serving over 1M monthly active users.",
			"Led containerization efforts using Docker & Kubernetes on Microsoft Azure.",
			"Improved server response time by 35% through Redis caching and DB indexing.",
		},
	},
	{
		Year:    "2022 - 2024",
		Role:    "Software Engineer II",
		Company: "Cloudscale Systems",
		Desc: []string{
			"Designed and built REST APIs and asynchronous worker pipelines using Python & FastAPI.",
			"Configured CI/CD automation templates lowering pipeline failure rates by 20%.",
		},
	},
	{
		Year:    "2020 - 2022",
		Role:    "Associate Engineer",
		Company: "ByteCorp Labs",
		Desc: []string{
			"Developed internal CLI tools to streamline developer environments, saving team members 3 hrs/week.",
			"Maintained legacy SQL databases and handled migration processes.",
		},
	},
}

// RenderExperience renders the work timeline
func RenderExperience(width int) string {
	doc := strings.Builder{}

	doc.WriteString(HeaderStyle.Render("💼 EXPERIENCE") + "\n\n")

	for _, job := range WorkExperience {
		// Year
		yearPart := TimelineYearStyle.Render(job.Year)
		
		// Details
		rolePart := TimelineRoleStyle.Render(job.Role)
		companyPart := TimelineCompanyStyle.Render(" @ " + job.Company)
		
		details := strings.Builder{}
		details.WriteString(rolePart + companyPart + "\n")
		for _, bullet := range job.Desc {
			details.WriteString("  • " + bullet + "\n")
		}

		// Join Year and Details with a pipeline spacer
		timelineRow := lipgloss.JoinHorizontal(
			lipgloss.Top,
			yearPart,
			" │ ",
			details.String(),
		)

		doc.WriteString(timelineRow + "\n")
	}

	return doc.String()
}

// RenderContact renders social and contact info
func RenderContact(width int) string {
	doc := strings.Builder{}

	doc.WriteString(HeaderStyle.Render("📬 CONTACT INFO") + "\n\n")
	doc.WriteString("Let's connect! I am always open to discussing new projects, technical writing, or career opportunities.\n\n")

	contactItems := [][]string{
		{"🌐 Website", "shreyas.dev"},
		{"🐙 GitHub", "github.com/shreyas"},
		{"💼 LinkedIn", "linkedin.com/in/shreyas"},
		{"📧 Email", "shreyas@example.com"},
		{"🐦 Twitter/X", "twitter.com/shreyas_dev"},
	}

	tableBuilder := strings.Builder{}
	for _, item := range contactItems {
		label := lipgloss.NewStyle().Foreground(Yellow).Bold(true).Width(15).Render(item[0])
		val := lipgloss.NewStyle().Foreground(Blue).Render(item[1])
		tableBuilder.WriteString(fmt.Sprintf("%s │ %s\n", label, val))
	}

	doc.WriteString(CardStyle.BorderForeground(Blue).Render(tableBuilder.String()) + "\n")
	doc.WriteString(lipgloss.NewStyle().Italic(true).Foreground(MochaSubtext).Render("Feel free to drop a message in the Guestbook section (Page 5)!") + "\n")

	return doc.String()
}

// RenderGuestbook renders guestbook entries and active form input helper
func RenderGuestbook(entries []db.Entry, formView string, isWriting bool, width int) string {
	doc := strings.Builder{}

	doc.WriteString(HeaderStyle.Render("📖 GUESTBOOK") + "\n")

	if isWriting {
		doc.WriteString(formView)
	} else {
		doc.WriteString("Press [W] or [ENTER] to leave a message in the guestbook!\n\n")
		
		doc.WriteString(TitleStyle.Render("Recent Entries:") + "\n\n")
		
		if len(entries) == 0 {
			doc.WriteString(lipgloss.NewStyle().Italic(true).Foreground(MochaSubtext).Render("No entries yet. Be the first one to sign the guestbook!") + "\n")
		} else {
			for _, entry := range entries {
				meta := fmt.Sprintf(
					"%s (%s) • %s",
					lipgloss.NewStyle().Foreground(Green).Bold(true).Render(entry.Username),
					lipgloss.NewStyle().Foreground(MochaOverlay).Render(entry.IPAddress),
					entry.CreatedAt.Format("2006-01-02 15:04"),
				)
				
				msgBox := lipgloss.NewStyle().
					Border(lipgloss.NormalBorder(), false, false, false, true).
					BorderForeground(Mauve).
					PaddingLeft(2).
					Render(entry.Message)

				doc.WriteString(fmt.Sprintf("%s\n%s\n\n", meta, msgBox))
			}
		}
	}

	return doc.String()
}
