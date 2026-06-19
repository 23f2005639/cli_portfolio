package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// CatState represents the behavior/emotion of the cat
type CatState string

const (
	StateIdle     CatState = "idle"
	StateSleeping CatState = "sleeping"
	StateHappy    CatState = "happy"
	StateCurious  CatState = "curious"
)

// Cat contains the state of the animated ASCII pet
type Cat struct {
	State        CatState
	Frame        int
	SpeechBubble string
	TicksLeft    int // ticks for speech bubble to persist
}

// NewCat initializes a new cat pet
func NewCat() *Cat {
	return &Cat{
		State:        StateIdle,
		Frame:        0,
		SpeechBubble: "Hello! Welcome to the portfolio! Purr...",
		TicksLeft:    8,
	}
}

// Update ticks the animation frame and handles speech bubble countdown
func (c *Cat) Update() {
	c.Frame++
	if c.TicksLeft > 0 {
		c.TicksLeft--
		if c.TicksLeft == 0 {
			c.SpeechBubble = ""
		}
	}
}

// SetState updates the cat's mood and sets a new speech line
func (c *Cat) SetState(state CatState, speech string) {
	c.State = state
	c.SpeechBubble = speech
	if speech != "" {
		c.TicksLeft = 6 // keep speech bubble for 6 ticks (~3 seconds)
	} else {
		c.TicksLeft = 0
	}
}

// Renders the cat ASCII art based on the current state and frame
func (c *Cat) Render(catStyle lipgloss.Style, bubbleStyle lipgloss.Style) string {
	var catLines []string

	// Alternate frames every update tick (frame % 2)
	alt := c.Frame % 2

	switch c.State {
	case StateSleeping:
		if alt == 0 {
			catLines = []string{
				"        /\\_/\\     /\\_/\\",
				"       /  █  \\___/  █  \\",
				"      /   ███████████   \\",
				"     |   █████████████   |",
				"     |   ██░░███░░████   |",
				"     |   ██░-███░-████   |",
				"      \\   ███▄█▄█████   /  Zzz",
				"       \\   █████████   /",
				"        \\   ██▀███▀   /",
				"         \\___________/",
			}
		} else {
			catLines = []string{
				"        /\\_/\\     /\\_/\\",
				"       /  █  \\___/  █  \\",
				"      /   ███████████   \\",
				"     |   █████████████   |",
				"     |   ██░░███░░████   |",
				"     |   ██░-███░-████   |",
				"      \\   ███▄█▄█████   /   zZ",
				"       \\   █████████   /",
				"        \\   ██▀███▀   /",
				"         \\___________/",
			}
		}
	case StateHappy:
		if alt == 0 {
			catLines = []string{
				"        /\\_/\\     /\\_/\\",
				"       /  █  \\___/  █  \\",
				"      /   ███████████   \\",
				"     |   █████████████   |",
				"     |   ██░░███░░████   |",
				"     |   ██░^███░^████   |  *mew*",
				"      \\   ███▀█▀█████   /",
				"       \\   █████████   /",
				"        \\   ██▀███▀   /",
				"         \\___________/",
			}
		} else {
			catLines = []string{
				"        /\\_/\\     /\\_/\\",
				"       /  █  \\___/  █  \\",
				"      /   ███████████   \\",
				"     |   █████████████   |",
				"     |   ██░░███░░████   |",
				"     |   ██░~███░~████   |  *purr*",
				"      \\   ███▀█▀█████   /",
				"       \\   █████████   /",
				"        \\   ██▀███▀   /",
				"         \\___________/",
			}
		}
	case StateCurious:
		if alt == 0 {
			catLines = []string{
				"        /\\_/\\     /\\_/\\",
				"       /  █  \\___/  █  \\",
				"      /   ███████████   \\",
				"     |   █████████████   |",
				"     |   ██░░███░░████   |  ?",
				"     |   ██░●███░●████   |",
				"      \\   ███▄█▄█████   /",
				"       \\   █████████   /",
				"        \\   ██▀███▀   /",
				"         \\___________/",
			}
		} else {
			catLines = []string{
				"        /\\_/\\     /\\_/\\",
				"       /  █  \\___/  █  \\",
				"      /   ███████████   \\",
				"     |   █████████████   |",
				"     |   ██░░███░░████   |  ?",
				"     |   ██░●███░○████   |",
				"      \\   ███▄█▄█████   /",
				"       \\   █████████   /",
				"        \\   ██▀███▀   /",
				"         \\___________/",
			}
		}
	case StateIdle:
		fallthrough
	default:
		if alt == 0 {
			catLines = []string{
				"        /\\_/\\     /\\_/\\",
				"       /  █  \\___/  █  \\",
				"      /   ███████████   \\",
				"     |   █████████████   |",
				"     |   ██░░███░░████   |",
				"     |   ██░●███░●████   |",
				"      \\   ███▄█▄█████   /",
				"       \\   █████████   /",
				"        \\   ██▀███▀   /",
				"         \\___________/",
			}
		} else {
			catLines = []string{
				"        /\\_/\\     /\\_/\\",
				"       /  █  \\___/  █  \\",
				"      /   ███████████   \\",
				"     |   █████████████   |",
				"     |   ██░░███░░████   |",
				"     |   ██░▀███░●████   |", // wink
				"      \\   ███▄█▄█████   /",
				"       \\   █████████   /",
				"        \\   ██▀███▀   /",
				"         \\___________/",
			}
		}
	}

	catArt := catStyle.Render(strings.Join(catLines, "\n"))

	if c.SpeechBubble != "" {
		// Render a nice speech bubble above the cat
		bubbleWidth := 22
		bubble := bubbleStyle.Render(
			fmt.Sprintf(" 💬 %s", wrapText(c.SpeechBubble, bubbleWidth)),
		)
		return bubble + "\n\n" + catArt
	}

	return "\n\n" + catArt
}

// Simple helper to wrap text to fit within a bubble
func wrapText(text string, limit int) string {
	words := strings.Fields(text)
	if len(words) == 0 {
		return ""
	}
	var lines []string
	currentLine := words[0]
	for _, word := range words[1:] {
		if len(currentLine)+1+len(word) > limit {
			lines = append(lines, currentLine)
			currentLine = word
		} else {
			currentLine += " " + word
		}
	}
	lines = append(lines, currentLine)
	return strings.Join(lines, "\n ")
}
