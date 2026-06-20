package tui

import (
	"fmt"
	"math"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"ssh-portfolio/db"
)

// Style definitions
var (
	// Colors (Catppuccin Mocha Palette)
	MochaBase    = lipgloss.Color("#000000")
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
)

// newStyle creates a style with the main background color by default to prevent resets from clearing it
func newStyle() lipgloss.Style {
	return lipgloss.NewStyle().Background(MochaBase)
}

// Base Styles
var (
	HeaderStyle = newStyle().
			Foreground(MochaCrust).
			Background(Mauve).
			Bold(true).
			Padding(0, 1).
			MarginRight(2)

	SecondaryTagStyle = newStyle().
			Foreground(MochaCrust).
			Background(Lavender).
			Padding(0, 1).
			MarginRight(2)

	TitleStyle = newStyle().
			Foreground(Mauve).
			Bold(true)

	SkillBadgeStyle = newStyle().
			Foreground(lipgloss.Color("#11111b")).
			Background(Lavender).
			Padding(0, 1).
			MarginRight(1).
			MarginBottom(1)

	InlineBadgeStyle = newStyle().
			Foreground(lipgloss.Color("#11111b")).
			Background(Blue).
			Padding(0, 1)

	CategoryBadgeStyle = newStyle().
			Foreground(lipgloss.Color("#11111b")).
			Background(Blue).
			Padding(0, 1).
			Width(8)

	CardStyle = newStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(MochaOverlay).
			Padding(1, 2).
			MarginBottom(1)

	SelectedCardStyle = newStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(Green).
				Padding(1, 2).
				MarginBottom(1)

	TimelineYearStyle = newStyle().
				Foreground(Yellow).
				Bold(true).
				Width(12)

	TimelineRoleStyle = newStyle().
				Foreground(MochaText).
				Bold(true)

	TimelineCompanyStyle = newStyle().
				Foreground(Sapphire).
				Italic(true)

	TorusStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#585b70"))

	BoxBorderStyle = lipgloss.NewStyle().
				Foreground(Green)

	IntroTitleStyle = lipgloss.NewStyle().
				Foreground(Mauve).
				Bold(true)

	IntroSubtitleStyle = lipgloss.NewStyle().
				Foreground(Yellow)

	IntroInstructStyle = lipgloss.NewStyle().
				Foreground(MochaText).
				Italic(true)
)

// RenderProgressBar draws a text-based progress bar using block characters
func renderProgressBar(percent int, barWidth int) string {
	filledCount := (percent * barWidth) / 100
	emptyCount := barWidth - filledCount

	filled := strings.Repeat("█", filledCount)
	empty := strings.Repeat("░", emptyCount)

	return filled + empty
}

// RenderAboutMe renders the About Me section personalized for Shreyas Namdeo
func RenderAboutMe(width int) string {
	doc := strings.Builder{}

	// Header line with border junction (right-side connection '├')
	bHeader := lipgloss.RoundedBorder()
	bHeader.Right = "├"
	previewHeaderStyle := newStyle().
		BorderStyle(bHeader).
		BorderForeground(MochaOverlay).
		Padding(0, 1)

	renderedTitle := previewHeaderStyle.Render("About Me")
	lineWidth := width - lipgloss.Width(renderedTitle)
	if lineWidth < 0 {
		lineWidth = 0
	}
	lineStyle := newStyle().Foreground(MochaOverlay)
	lineStr := lineStyle.Render(strings.Repeat("─", lineWidth))
	headerLine := lipgloss.JoinHorizontal(lipgloss.Center, renderedTitle, lineStr)
	doc.WriteString(headerLine + "\n\n")

	bioText := "Greetings, I'm Shreyas Namdeo, an AI enthusiast teaching machines to think (and secretly wondering why they won't do my assignments). Currently delving into Agentic AI—because why settle for ordinary when you can have an AI with a personality crisis? Let's connect and chat about AI!"
	bioRendered := newStyle().Foreground(MochaText).Width(width).Render(bioText)
	doc.WriteString(bioRendered + "\n\n")

	doc.WriteString(TitleStyle.Render("CURRENTLY LEARNING") + "\n\n")
	learningItems := [][]string{
		{"Agentic AI", "LangChain & LlamaIndex agents"},
		{"Python for ML", "Data pipelines, fine-tuning, RAG"},
		{"System Design", "Scalable & distributed systems"},
		{"Open Source", "Contributing to developer tools"},
	}
	
	learningItemStyle := newStyle().
		Border(lipgloss.NormalBorder(), false, false, false, true).
		BorderForeground(Yellow).
		PaddingLeft(1).
		MarginLeft(2).
		Width(width - 4)

	for _, item := range learningItems {
		label := newStyle().Foreground(Yellow).Bold(true).Render(item[0])
		desc := newStyle().Foreground(MochaSubtext).Render(item[1])
		cardContent := fmt.Sprintf("%s: %s", label, desc)
		doc.WriteString(learningItemStyle.Render(cardContent) + "\n")
	}
	doc.WriteString("\n")

	doc.WriteString(TitleStyle.Render("CAPABILITY MATRIX") + "\n\n")
	skills := []struct {
		Name     string
		Category string
		Percent  int
	}{
		{"Python", "Core", 90},
		{"LangChain / LlamaIndex", "AI/ML", 87},
		{"RAG & Agentic Systems", "AI/ML", 85},
		{"OpenAI / HuggingFace APIs", "AI/ML", 83},
		{"Machine Learning", "AI/ML", 76},
		{"FastAPI / REST", "Web", 80},
		{"React / TypeScript", "Web", 74},
		{"Docker / Linux", "Infra", 70},
	}

	leftCol := strings.Builder{}
	rightCol := strings.Builder{}
	
	colWidth := (width - 6) / 2
	if colWidth < 25 {
		colWidth = 25
	}
	
	cardWidth := colWidth - 4
	if cardWidth < 15 {
		cardWidth = 15
	}

	itemStyle := newStyle().
		Border(lipgloss.NormalBorder(), false, false, false, true).
		BorderForeground(Sapphire).
		PaddingLeft(1).
		MarginLeft(2).
		Width(cardWidth)

	for i, s := range skills {
		bar := renderProgressBar(s.Percent, 8)
		barColored := newStyle().Foreground(Green).Render(bar)
		bracketsStyle := newStyle().Foreground(MochaOverlay)
		barWithBrackets := bracketsStyle.Render("[") + barColored + bracketsStyle.Render("]")
		
		percentPart := newStyle().Foreground(Green).Render(fmt.Sprintf("%2d%%", s.Percent))
		
		// Determine label and padding so the progress bars align perfectly
		label := s.Name
		if len(label) > 14 {
			label = label[:11] + "..."
		}
		labelWithPadding := fmt.Sprintf("%-14s", label)
		namePart := newStyle().Foreground(MochaText).Bold(true).Render(labelWithPadding)
		
		cardContent := fmt.Sprintf("%s %s %s", namePart, barWithBrackets, percentPart)
		renderedCard := itemStyle.Render(cardContent)
		
		if i%2 == 0 {
			leftCol.WriteString(renderedCard + "\n")
		} else {
			rightCol.WriteString(renderedCard + "\n")
		}
	}
	
	renderedMatrix := lipgloss.JoinHorizontal(lipgloss.Top,
		leftCol.String(),
		"  ",
		rightCol.String(),
	)
	doc.WriteString(renderedMatrix + "\n")

	// Footer line with border junction (left-side connection '┤')
	bFooter := lipgloss.RoundedBorder()
	bFooter.Left = "┤"
	previewFooterStyle := newStyle().
		BorderStyle(bFooter).
		BorderForeground(MochaOverlay).
		Padding(0, 1)

	footerText := "Status: Exploring Agentic AI"
	renderedFooterInfo := previewFooterStyle.Render(footerText)
	footerLineWidth := width - lipgloss.Width(renderedFooterInfo)
	if footerLineWidth < 0 {
		footerLineWidth = 0
	}
	footerLineStr := lineStyle.Render(strings.Repeat("─", footerLineWidth))
	footerLine := lipgloss.JoinHorizontal(lipgloss.Center, footerLineStr, renderedFooterInfo)
	doc.WriteString(footerLine + "\n")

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
		Title: "Arduino-Weather-Station",
		Desc:  "A self-contained environmental monitoring station built on the Arduino Uno R4 WiFi. It reads temperature and humidity from a DHT22 sensor and barometric pressure from a BMP280, displays data on a SH1106 OLED across six rotating screens, and serves a live web dashboard.",
		Tech:  []string{"TypeScript", "Arduino", "C++"},
		Link:  "github.com/23f2005639/Arduino-Weather-Station",
	},
	{
		Title: "banana-classifier",
		Desc:  "A machine learning classifier repository built to detect and classify bananas.",
		Tech:  []string{"Python", "Machine Learning"},
		Link:  "github.com/23f2005639/banana-classifier",
	},
	{
		Title: "brain_tumor_detector",
		Desc:  "A convolutional neural network (CNN) model built to detect brain tumors via MRI scans.",
		Tech:  []string{"Jupyter Notebook", "Python", "CNN"},
		Link:  "github.com/23f2005639/brain_tumor_detector",
	},
}

// RenderProjects renders the projects list, highlighting the selected project
func RenderProjects(selectedIndex int, width int) string {
	doc := strings.Builder{}

	if len(ProjectsList) == 0 {
		doc.WriteString(newStyle().Italic(true).Foreground(MochaSubtext).Render("Loading repositories from GitHub...") + "\n")
		return doc.String()
	}

	// Dynamic Layout: If width is too small, fallback to single pane
	if width < 55 {
		headerLine := lipgloss.JoinHorizontal(lipgloss.Center, 
			HeaderStyle.Render("Projects"),
			newStyle().Foreground(MochaSubtext).Render(fmt.Sprintf("%d items", len(ProjectsList))),
		)
		doc.WriteString(headerLine + "\n\n")

		startIdx := 0
		windowSize := 4
		if selectedIndex >= windowSize {
			startIdx = selectedIndex - windowSize + 1
		}
		endIdx := startIdx + windowSize
		if endIdx > len(ProjectsList) {
			endIdx = len(ProjectsList)
			startIdx = endIdx - windowSize
			if startIdx < 0 {
				startIdx = 0
			}
		}

		for i := startIdx; i < endIdx; i++ {
			proj := ProjectsList[i]
			techStr := ""
			if len(proj.Tech) > 0 {
				techStr = proj.Tech[0]
			}
			
			if i == selectedIndex {
				itemTitle := newStyle().Foreground(Mauve).Bold(true).Render(proj.Title)
				itemSub := newStyle().Foreground(MochaText).Render("Tech: " + techStr)
				renderedItem := newStyle().
					Border(lipgloss.NormalBorder(), false, false, false, true).
					BorderForeground(Mauve).
					PaddingLeft(1).
					Render(itemTitle + "\n" + itemSub)
				doc.WriteString(renderedItem + "\n\n")
			} else {
				itemTitle := newStyle().Foreground(MochaSubtext).Render(proj.Title)
				itemSub := newStyle().Foreground(MochaOverlay).Render("Tech: " + techStr)
				doc.WriteString(newStyle().PaddingLeft(2).Render(itemTitle+"\n"+itemSub) + "\n\n")
			}
		}

		doc.WriteString(newStyle().Foreground(MochaOverlay).Render(strings.Repeat("─", width)) + "\n\n")

		if selectedIndex >= 0 && selectedIndex < len(ProjectsList) {
			proj := ProjectsList[selectedIndex]

			// Header line with border junction (right-side connection '├')
			bHeader := lipgloss.RoundedBorder()
			bHeader.Right = "├"
			previewHeaderStyle := newStyle().
				BorderStyle(bHeader).
				BorderForeground(MochaOverlay).
				Padding(0, 1)

			renderedTitle := previewHeaderStyle.Render(proj.Title)
			lineWidth := width - lipgloss.Width(renderedTitle)
			if lineWidth < 0 {
				lineWidth = 0
			}
			lineStyle := newStyle().Foreground(MochaOverlay)
			lineStr := lineStyle.Render(strings.Repeat("─", lineWidth))
			headerLine := lipgloss.JoinHorizontal(lipgloss.Center, renderedTitle, lineStr)

			// Content (no card border wrapper)
			descStyle := newStyle().Foreground(MochaText).Width(width - 4)
			descRendered := descStyle.Render(proj.Desc)

			var techBadges []string
			for _, t := range proj.Tech {
				techBadges = append(techBadges, SkillBadgeStyle.Render(t))
			}
			techStrJoined := strings.Join(techBadges, " ")

			// Footer line with border junction (left-side connection '┤')
			bFooter := lipgloss.RoundedBorder()
			bFooter.Left = "┤"
			previewFooterStyle := newStyle().
				BorderStyle(bFooter).
				BorderForeground(MochaOverlay).
				Padding(0, 1)

			footerText := "🔗 " + proj.Link
			if len(footerText) > width - 8 {
				footerText = footerText[:width - 11] + "..."
			}
			renderedFooterInfo := previewFooterStyle.Render(footerText)
			footerLineWidth := width - lipgloss.Width(renderedFooterInfo)
			if footerLineWidth < 0 {
				footerLineWidth = 0
			}
			footerLineStr := lineStyle.Render(strings.Repeat("─", footerLineWidth))
			footerLine := lipgloss.JoinHorizontal(lipgloss.Center, footerLineStr, renderedFooterInfo)

			// Write all components
			doc.WriteString(headerLine + "\n\n")
			doc.WriteString(descRendered + "\n\n")
			doc.WriteString(techStrJoined + "\n\n")
			doc.WriteString(footerLine + "\n")
		}
		return doc.String()
	}

	// Dual-pane layout: List on left, Details on right
	leftWidth := width / 3
	if leftWidth < 25 {
		leftWidth = 25
	}
	rightWidth := width - leftWidth - 2 // spacing is 2

	leftColumn := strings.Builder{}
	rightColumn := strings.Builder{}

	// Headers
	leftHeader := lipgloss.JoinHorizontal(lipgloss.Center, 
		HeaderStyle.Render("Projects"),
		newStyle().Foreground(MochaSubtext).Render(fmt.Sprintf("%d items", len(ProjectsList))),
	)
	leftColumn.WriteString(leftHeader + "\n\n")

	// Render list to leftColumn
	startIdx := 0
	windowSize := 6
	if selectedIndex >= windowSize {
		startIdx = selectedIndex - windowSize + 1
	}
	endIdx := startIdx + windowSize
	if endIdx > len(ProjectsList) {
		endIdx = len(ProjectsList)
		startIdx = endIdx - windowSize
		if startIdx < 0 {
			startIdx = 0
		}
	}

	if startIdx > 0 {
		leftColumn.WriteString(newStyle().Foreground(MochaOverlay).Render("  ...") + "\n")
	}

	for i := startIdx; i < endIdx; i++ {
		proj := ProjectsList[i]
		techStr := ""
		if len(proj.Tech) > 0 {
			techStr = proj.Tech[0]
		}
		
		if i == selectedIndex {
			itemTitle := newStyle().Foreground(Mauve).Bold(true).Render(proj.Title)
			itemSub := newStyle().Foreground(MochaText).Render("Tech: " + techStr)
			
			renderedItem := itemTitle + "\n" + itemSub
			renderedItem = newStyle().
				Border(lipgloss.NormalBorder(), false, false, false, true).
				BorderForeground(Mauve).
				PaddingLeft(1).
				Render(renderedItem)
				
			leftColumn.WriteString(renderedItem + "\n\n")
		} else {
			itemTitle := newStyle().Foreground(MochaSubtext).Render(proj.Title)
			itemSub := newStyle().Foreground(MochaOverlay).Render("Tech: " + techStr)
			
			renderedItem := newStyle().PaddingLeft(2).Render(itemTitle + "\n" + itemSub)
			leftColumn.WriteString(renderedItem + "\n\n")
		}
	}

	if endIdx < len(ProjectsList) {
		leftColumn.WriteString(newStyle().Foreground(MochaOverlay).Render("  ...") + "\n")
	}

	// Render details card to rightColumn
	if selectedIndex >= 0 && selectedIndex < len(ProjectsList) {
		proj := ProjectsList[selectedIndex]

		// Header line with border junction (right-side connection '├')
		bHeader := lipgloss.RoundedBorder()
		bHeader.Right = "├"
		previewHeaderStyle := newStyle().
			BorderStyle(bHeader).
			BorderForeground(MochaOverlay).
			Padding(0, 1)

		renderedTitle := previewHeaderStyle.Render(proj.Title)
		lineWidth := rightWidth - lipgloss.Width(renderedTitle)
		if lineWidth < 0 {
			lineWidth = 0
		}
		lineStyle := newStyle().Foreground(MochaOverlay)
		lineStr := lineStyle.Render(strings.Repeat("─", lineWidth))
		headerLine := lipgloss.JoinHorizontal(lipgloss.Center, renderedTitle, lineStr)

		// Content (no card border wrapper)
		descStyle := newStyle().Foreground(MochaText).Width(rightWidth - 4)
		descRendered := descStyle.Render(proj.Desc)

		var techBadges []string
		for _, t := range proj.Tech {
			techBadges = append(techBadges, SkillBadgeStyle.Render(t))
		}
		techStrJoined := strings.Join(techBadges, " ")

		// Footer line with border junction (left-side connection '┤')
		bFooter := lipgloss.RoundedBorder()
		bFooter.Left = "┤"
		previewFooterStyle := newStyle().
			BorderStyle(bFooter).
			BorderForeground(MochaOverlay).
			Padding(0, 1)

		footerText := "🔗 " + proj.Link
		if len(footerText) > rightWidth - 8 {
			footerText = footerText[:rightWidth - 11] + "..."
		}
		renderedFooterInfo := previewFooterStyle.Render(footerText)
		footerLineWidth := rightWidth - lipgloss.Width(renderedFooterInfo)
		if footerLineWidth < 0 {
			footerLineWidth = 0
		}
		footerLineStr := lineStyle.Render(strings.Repeat("─", footerLineWidth))
		footerLine := lipgloss.JoinHorizontal(lipgloss.Center, footerLineStr, renderedFooterInfo)

		// Write all components to rightColumn
		rightColumn.WriteString(headerLine + "\n\n")
		rightColumn.WriteString(descRendered + "\n\n")
		rightColumn.WriteString(techStrJoined + "\n\n")
		rightColumn.WriteString(footerLine + "\n")
	}

	layout := lipgloss.JoinHorizontal(lipgloss.Top, 
		newStyle().Width(leftWidth).Render(leftColumn.String()),
		"  ",
		newStyle().Width(rightWidth).Render(rightColumn.String()),
	)

	doc.WriteString(layout)
	return doc.String()
}

func maxVal(a, b int) int {
	if a > b {
		return a
	}
	return b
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
		Year:    "2025 - PRES",
		Role:    "AI/ML Lead",
		Company: "Google Developer Club",
		Desc: []string{
			"Directing agentic AI and RAG pipeline initiatives.",
			"Delivering production-ready systems, focusing on multi-agent collaboration.",
			"Hosting workshops on LLM fundamentals and AI application development.",
		},
	},
	{
		Year:    "2023 - PRES",
		Role:    "B.Sc. Data Science & Applications",
		Company: "IIT Madras",
		Desc: []string{
			"Focusing on data structures, machine learning, and AI pipelines.",
			"Current GPA: 8.23",
		},
	},
	{
		Year:    "2023 - PRES",
		Role:    "Integrated MCA",
		Company: "Devi Ahilya Vishwavidyalaya, Indore",
		Desc: []string{
			"Advanced computer science coursework and software development.",
			"Current GPA: 8.5",
		},
	},
	{
		Year:    "2020 - 2023",
		Role:    "Higher Secondary & Secondary",
		Company: "Advanced Academy, Indore",
		Desc: []string{
			"Class XII Higher Secondary Education (GPA: 91%)",
			"Class X Secondary Education (GPA: 93%)",
		},
	},
}

// RenderExperience renders the work timeline
func RenderExperience(width int) string {
	doc := strings.Builder{}

	// Header line with border junction (right-side connection '├')
	bHeader := lipgloss.RoundedBorder()
	bHeader.Right = "├"
	previewHeaderStyle := newStyle().
		BorderStyle(bHeader).
		BorderForeground(MochaOverlay).
		Padding(0, 1)

	renderedTitle := previewHeaderStyle.Render("Experience")
	lineWidth := width - lipgloss.Width(renderedTitle)
	if lineWidth < 0 {
		lineWidth = 0
	}
	lineStyle := newStyle().Foreground(MochaOverlay)
	lineStr := lineStyle.Render(strings.Repeat("─", lineWidth))
	headerLine := lipgloss.JoinHorizontal(lipgloss.Center, renderedTitle, lineStr)
	doc.WriteString(headerLine + "\n\n")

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

		detailsWidth := width - 15
		if detailsWidth < 15 {
			detailsWidth = 15
		}
		detailsStyle := newStyle().Width(detailsWidth)

		// Join Year and Details with a pipeline spacer
		timelineRow := lipgloss.JoinHorizontal(
			lipgloss.Top,
			yearPart,
			" │ ",
			detailsStyle.Render(details.String()),
		)

		doc.WriteString(timelineRow + "\n")
	}
	doc.WriteString("\n")

	// Footer line with border junction (left-side connection '┤')
	bFooter := lipgloss.RoundedBorder()
	bFooter.Left = "┤"
	previewFooterStyle := newStyle().
		BorderStyle(bFooter).
		BorderForeground(MochaOverlay).
		Padding(0, 1)

	footerText := "Journey & Education"
	renderedFooterInfo := previewFooterStyle.Render(footerText)
	footerLineWidth := width - lipgloss.Width(renderedFooterInfo)
	if footerLineWidth < 0 {
		footerLineWidth = 0
	}
	footerLineStr := lineStyle.Render(strings.Repeat("─", footerLineWidth))
	footerLine := lipgloss.JoinHorizontal(lipgloss.Center, footerLineStr, renderedFooterInfo)
	doc.WriteString(footerLine + "\n")

	return doc.String()
}

// RenderContact renders social and contact info
func RenderContact(width int) string {
	doc := strings.Builder{}

	// Header line with border junction (right-side connection '├')
	bHeader := lipgloss.RoundedBorder()
	bHeader.Right = "├"
	previewHeaderStyle := newStyle().
		BorderStyle(bHeader).
		BorderForeground(MochaOverlay).
		Padding(0, 1)

	renderedTitle := previewHeaderStyle.Render("Contact")
	lineWidth := width - lipgloss.Width(renderedTitle)
	if lineWidth < 0 {
		lineWidth = 0
	}
	lineStyle := newStyle().Foreground(MochaOverlay)
	lineStr := lineStyle.Render(strings.Repeat("─", lineWidth))
	headerLine := lipgloss.JoinHorizontal(lipgloss.Center, renderedTitle, lineStr)
	doc.WriteString(headerLine + "\n\n")

	doc.WriteString("I am always open to discussing new projects, collaboration, or career opportunities.\n\n")

	contactItems := [][]string{
		{"Github Profile", "github.com/23f2005639"},
		{"LinkedIn", "linkedin.com/in/shreyas-namdeo-2119b0290"},
		{"Email", "namdeoshreyaslink@gmail.com"},
		{"Alt Email", "namdeoshreyas@gmail.com"},
		{"Phone Number", "+91-9826411080"},
		{"Location", "Indore, MP"},
	}

	tableBuilder := strings.Builder{}
	for _, item := range contactItems {
		label := newStyle().Foreground(Yellow).Bold(true).Width(15).Render(item[0])
		val := newStyle().Foreground(Blue).Render(item[1])
		tableBuilder.WriteString(fmt.Sprintf("%s │ %s\n", label, val))
	}

	cardWidth := width - 4
	if cardWidth < 20 {
		cardWidth = 20
	}
	contactCardStyle := CardStyle.Copy().BorderForeground(Blue).Width(cardWidth)
	doc.WriteString(contactCardStyle.Render(tableBuilder.String()) + "\n\n")

	// Footer line with border junction (left-side connection '┤')
	bFooter := lipgloss.RoundedBorder()
	bFooter.Left = "┤"
	previewFooterStyle := newStyle().
		BorderStyle(bFooter).
		BorderForeground(MochaOverlay).
		Padding(0, 1)

	footerText := "Let's connect!"
	renderedFooterInfo := previewFooterStyle.Render(footerText)
	footerLineWidth := width - lipgloss.Width(renderedFooterInfo)
	if footerLineWidth < 0 {
		footerLineWidth = 0
	}
	footerLineStr := lineStyle.Render(strings.Repeat("─", footerLineWidth))
	footerLine := lipgloss.JoinHorizontal(lipgloss.Center, footerLineStr, renderedFooterInfo)
	doc.WriteString(footerLine + "\n")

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
			doc.WriteString(newStyle().Italic(true).Foreground(MochaSubtext).Render("No entries yet. Be the first one to sign the guestbook!") + "\n")
		} else {
			for _, entry := range entries {
				meta := fmt.Sprintf(
					"%s (%s) • %s",
					newStyle().Foreground(Green).Bold(true).Render(entry.Username),
					newStyle().Foreground(MochaOverlay).Render(entry.IPAddress),
					entry.CreatedAt.Format("2006-01-02 15:04"),
				)
				
				msgWidth := width - 12
				if msgWidth < 15 {
					msgWidth = 15
				}
				msgBox := newStyle().
					Border(lipgloss.NormalBorder(), false, false, false, true).
					BorderForeground(Mauve).
					PaddingLeft(2).
					Width(msgWidth).
					Render(entry.Message)

				doc.WriteString(fmt.Sprintf("%s\n%s\n\n", meta, msgBox))
			}
		}
	}

	return doc.String()
}

// QuizQuestion represents a single question in the TUI interactive quiz
type QuizQuestion struct {
	Text    string
	Options []string
	Correct int
}

var QuizQuestions = []QuizQuestion{
	{
		Text: "What does RAG stand for in the context of Large Language Models?",
		Options: []string{
			"Random Access Generation",
			"Retrieval-Augmented Generation",
			"Reciprocal Action Gradient",
			"Read-Apply-Generate",
		},
		Correct: 1,
	},
	{
		Text: "Which library is most popular for building multi-agent state machines in Python?",
		Options: []string{
			"LangGraph",
			"TensorFlow",
			"FastAPI",
			"NumPy",
		},
		Correct: 0,
	},
	{
		Text: "What is the main advantage of a pure-Go SQLite driver (like modernc.org/sqlite)?",
		Options: []string{
			"It is faster than standard C-based drivers",
			"It doesn't require CGO/GCC, enabling easy cross-compilation",
			"It supports distributed replication out of the box",
			"It is written in Python",
		},
		Correct: 1,
	},
	{
		Text: "What does the temperature parameter control in LLM sampling?",
		Options: []string{
			"The GPU heat dissipation rate",
			"The creativity and randomness of generated text",
			"The maximum token count of context window",
			"The networking timeout delay",
		},
		Correct: 1,
	},
}

// RenderQuiz renders the interactive TUI quiz game
func RenderQuiz(activeQ int, selectedOpt int, score int, isFinished bool, submitted bool, showFeedback string, width int) string {
	doc := strings.Builder{}

	// Header line with border junction (right-side connection '├')
	bHeader := lipgloss.RoundedBorder()
	bHeader.Right = "├"
	previewHeaderStyle := newStyle().
		BorderStyle(bHeader).
		BorderForeground(MochaOverlay).
		Padding(0, 1)

	renderedTitle := previewHeaderStyle.Render("Quiz")
	lineWidth := width - lipgloss.Width(renderedTitle)
	if lineWidth < 0 {
		lineWidth = 0
	}
	lineStyle := newStyle().Foreground(MochaOverlay)
	lineStr := lineStyle.Render(strings.Repeat("─", lineWidth))
	headerLine := lipgloss.JoinHorizontal(lipgloss.Center, renderedTitle, lineStr)
	doc.WriteString(headerLine + "\n\n")

	if isFinished {
		doc.WriteString(TitleStyle.Render("QUIZ COMPLETED!") + "\n\n")
		doc.WriteString(fmt.Sprintf("Your Final Score: %s\n\n", newStyle().Foreground(Green).Bold(true).Render(fmt.Sprintf("%d / %d", score, len(QuizQuestions)))))

		var rating string
		if score == len(QuizQuestions) {
			rating = "Excellent! You are an AI/ML Master!"
		} else if score >= len(QuizQuestions)-1 {
			rating = "Great job! You know your agentic systems!"
		} else {
			rating = "Nice try! Keep learning in public!"
		}
		doc.WriteString(newStyle().Foreground(Yellow).Render(rating) + "\n\n")
		doc.WriteString("Press [R] to restart the quiz, or use tab/number keys to navigate elsewhere.\n\n")

		// Footer line with border junction (left-side connection '┤')
		bFooter := lipgloss.RoundedBorder()
		bFooter.Left = "┤"
		previewFooterStyle := newStyle().
			BorderStyle(bFooter).
			BorderForeground(MochaOverlay).
			Padding(0, 1)

		footerText := fmt.Sprintf("Final Score: %d/%d", score, len(QuizQuestions))
		renderedFooterInfo := previewFooterStyle.Render(footerText)
		footerLineWidth := width - lipgloss.Width(renderedFooterInfo)
		if footerLineWidth < 0 {
			footerLineWidth = 0
		}
		footerLineStr := lineStyle.Render(strings.Repeat("─", footerLineWidth))
		footerLine := lipgloss.JoinHorizontal(lipgloss.Center, footerLineStr, renderedFooterInfo)
		doc.WriteString(footerLine + "\n")

		return doc.String()
	}

	q := QuizQuestions[activeQ]
	
	questionStyle := TitleStyle.Copy().Foreground(Blue).Width(width - 4)
	doc.WriteString(questionStyle.Render(q.Text) + "\n\n")

	for i, opt := range q.Options {
		indicator := " [ ] "
		style := newStyle().Foreground(MochaText)

		if i == selectedOpt {
			indicator = " [➔] "
			style = style.Foreground(Green).Bold(true)
		}

		optWidth := width - 10
		if optWidth < 15 {
			optWidth = 15
		}
		optStyle := style.Width(optWidth)
		doc.WriteString(optStyle.Render(fmt.Sprintf("%s%s", indicator, opt)) + "\n")
	}

	doc.WriteString("\n")

	if submitted {
		doc.WriteString(showFeedback + "\n\n")
		doc.WriteString("Press [ENTER] to continue...\n\n")
	} else {
		doc.WriteString("Use UP/DOWN arrows (or J/K) to select your answer and press [ENTER] to submit!\n\n")
	}

	// Footer line with border junction (left-side connection '┤')
	bFooter := lipgloss.RoundedBorder()
	bFooter.Left = "┤"
	previewFooterStyle := newStyle().
		BorderStyle(bFooter).
		BorderForeground(MochaOverlay).
		Padding(0, 1)

	footerText := fmt.Sprintf("Question %d of %d", activeQ+1, len(QuizQuestions))
	renderedFooterInfo := previewFooterStyle.Render(footerText)
	footerLineWidth := width - lipgloss.Width(renderedFooterInfo)
	if footerLineWidth < 0 {
		footerLineWidth = 0
	}
	footerLineStr := lineStyle.Render(strings.Repeat("─", footerLineWidth))
	footerLine := lipgloss.JoinHorizontal(lipgloss.Center, footerLineStr, renderedFooterInfo)
	doc.WriteString(footerLine + "\n")

	return doc.String()
}

// RenderIntro renders a full-screen rotating 3D ASCII torus with centered welcome box
func RenderIntro(width, height int, A, B float64) string {
	R1 := 0.9
	R2 := 2.0
	K2 := 5.0
	
	K1 := float64(width) * K2 * 1.2 / (8.0 * (R1 + R2))
	if float64(height)*2.0 < float64(width) {
		K1 = float64(height) * K2 * 0.6 / (R1 + R2)
	}

	screen := make([][]byte, height)
	for i := range screen {
		screen[i] = make([]byte, width)
		for j := range screen[i] {
			screen[i][j] = ' '
		}
	}
	
	zbuffer := make([][]float64, height)
	for i := range zbuffer {
		zbuffer[i] = make([]float64, width)
	}

	cosA, sinA := math.Cos(A), math.Sin(A)
	cosB, sinB := math.Cos(B), math.Sin(B)

	thetaStep := 0.07
	phiStep := 0.02

	for theta := 0.0; theta < 2*math.Pi; theta += thetaStep {
		costheta, sintheta := math.Cos(theta), math.Sin(theta)
		for phi := 0.0; phi < 2*math.Pi; phi += phiStep {
			cosphi, sinphi := math.Cos(phi), math.Sin(phi)

			circleX := R2 + R1*costheta
			circleY := R1*sintheta

			x := circleX*(cosB*cosphi+sinA*sinB*sinphi) - circleY*cosA*sinB
			y := circleX*(sinB*cosphi-sinA*cosB*sinphi) + circleY*cosA*cosB
			z := K2 + cosA*circleX*sinphi + circleY*sinA
			ooz := 1.0 / z

			xp := int(float64(width)/2.0 + K1*ooz*x*2.0)
			yp := int(float64(height)/2.0 + K1*ooz*y)

			if xp >= 0 && xp < width && yp >= 0 && yp < height {
				L := cosphi*costheta*sinB - cosA*costheta*sinphi - sinA*sintheta + cosB*(cosA*sintheta-costheta*sinA*sinphi)
				
				if L > 0 {
					if ooz > zbuffer[yp][xp] {
						zbuffer[yp][xp] = ooz
						chars := ".,-~:;=!*#$@"
						luminanceIdx := int(L * 8)
						if luminanceIdx < 0 {
							luminanceIdx = 0
						}
						if luminanceIdx >= len(chars) {
							luminanceIdx = len(chars) - 1
						}
						screen[yp][xp] = chars[luminanceIdx]
					}
				}
			}
		}
	}

	boxW := 42
	boxH := 7
	bx := (width - boxW) / 2
	by := (height - boxH) / 2

	var rows []string
	for y := 0; y < height; y++ {
		if y < by || y >= by+boxH || bx < 0 || by < 0 {
			rows = append(rows, TorusStyle.Render(string(screen[y])))
		} else {
			leftPart := TorusStyle.Render(string(screen[y][0:bx]))
			rightPart := TorusStyle.Render(string(screen[y][bx+boxW : width]))

			var middlePart string
			if y == by || y == by+boxH-1 {
				borderStr := strings.Repeat("─", boxW-2)
				if y == by {
					middlePart = BoxBorderStyle.Render("╭" + borderStr + "╮")
				} else {
					middlePart = BoxBorderStyle.Render("╰" + borderStr + "╯")
				}
			} else {
				leftBorder := BoxBorderStyle.Render("│")
				rightBorder := BoxBorderStyle.Render("│")

				contentIndex := y - by - 1
				var contentText string
				switch contentIndex {
				case 0:
					text := "SHREYAS'S"
					padding := (boxW - 2 - len(text)) / 2
					contentText = strings.Repeat(" ", padding) + IntroTitleStyle.Render(text) + strings.Repeat(" ", boxW-2-padding-len(text))
				case 1:
					text := "CLI PORTFOLIO SERVER"
					padding := (boxW - 2 - len(text)) / 2
					contentText = strings.Repeat(" ", padding) + IntroSubtitleStyle.Render(text) + strings.Repeat(" ", boxW-2-padding-len(text))
				case 3:
					text := "[ Press ENTER to continue ]"
					padding := (boxW - 2 - len(text)) / 2
					contentText = strings.Repeat(" ", padding) + IntroInstructStyle.Render(text) + strings.Repeat(" ", boxW-2-padding-len(text))
				default:
					contentText = strings.Repeat(" ", boxW-2)
				}
				middlePart = leftBorder + contentText + rightBorder
			}
			rows = append(rows, leftPart+middlePart+rightPart)
		}
	}

	return strings.Join(rows, "\n")
}

