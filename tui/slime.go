package tui

import (
	"fmt"
	"math"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// SlimeState represents the behavior/emotion of the interactive slime pet
type SlimeState string

const (
	StateIdle     SlimeState = "idle"
	StateSleeping SlimeState = "sleeping"
	StateHappy    SlimeState = "happy"
	StateCurious  SlimeState = "curious"
)

// Slime contains the state of the interactive wiggling TUI pet
type Slime struct {
	State        SlimeState
	Tick         int
	SpeechBubble string
	TicksLeft    int // ticks for speech bubble to persist
}

// NewSlime initializes a new slime pet
func NewSlime() *Slime {
	return &Slime{
		State:        StateIdle,
		Tick:         0,
		SpeechBubble: "Hello! Welcome to the portfolio! Slurp!",
		TicksLeft:    8,
	}
}

// Update handles speech bubble countdown
func (s *Slime) Update() {
	if s.TicksLeft > 0 {
		s.TicksLeft--
		if s.TicksLeft == 0 {
			s.SpeechBubble = ""
		}
	}
}

// UpdateTick increments the animation clock
func (s *Slime) UpdateTick() {
	s.Tick++
}

// SetState updates the slime's mood and sets a new speech line
func (s *Slime) SetState(state SlimeState, speech string) {
	s.State = state
	s.SpeechBubble = speech
	if speech != "" {
		s.TicksLeft = 6 // keep speech bubble for 6 ticks (~3 seconds)
	} else {
		s.TicksLeft = 0
	}
}

// Render the squishing/bouncing slime pet
func (s *Slime) Render(baseStyle lipgloss.Style, bubbleStyle lipgloss.Style) string {
	width := 28
	height := 10

	screen := make([][]rune, height)
	for i := range screen {
		screen[i] = make([]rune, width)
		for j := range screen[i] {
			screen[i][j] = ' '
		}
	}

	cx := float64(width) / 2.0
	bottomY := float64(height - 1)

	// Custom wiggle frequency and amplitude based on state
	speed := 0.2
	amp := 0.15
	if s.State == StateHappy {
		speed = 0.4
		amp = 0.25
	} else if s.State == StateSleeping {
		speed = 0.08
		amp = 0.05
	}

	// Calculate squish factor using sine wave
	t := float64(s.Tick) * speed
	squish := math.Sin(t)
	
	// rx and ry (ellipse radii)
	rx := 7.0 * (1.0 + amp*squish)
	ry := 3.5 * (1.0 - amp*squish)

	// Center cy is adjusted so the slime rests on the bottom
	cy := bottomY - ry

	// Bouncing offset for Happy state
	bounceY := 0.0
	if s.State == StateHappy {
		bounce := math.Max(0.0, math.Sin(t)) // jump only on positive phase
		bounceY = bounce * 2.0
		cy -= bounceY
	}

	// Draw slime body
	for y := 0; y < height; y++ {
		dy := float64(y) - cy
		for x := 0; x < width; x++ {
			dx := float64(x) - cx
			
			// Ellipse formula with aspect ratio correction
			// character height-to-width ratio is ~2:1, so we scale dx by 0.5
			val := (dx*0.5)*(dx*0.5)/(rx*rx) + (dy)*(dy)/(ry*ry)
			if val <= 1.0 {
				// Soft gradient body
				if val <= 0.3 {
					screen[y][x] = '@'
				} else if val <= 0.7 {
					screen[y][x] = '#'
				} else {
					screen[y][x] = '*'
				}
			}
		}
	}

	// Overlay Face relative to current center
	fcy := int(math.Round(cy))
	fcx := int(math.Round(cx))

	var eyeL, eyeR rune = '•', '•'
	var mouth rune = 'v'

	switch s.State {
	case StateSleeping:
		eyeL, eyeR = '-', '-'
		mouth = 'o'
	case StateHappy:
		eyeL, eyeR = '^', '^'
		mouth = 'D'
	case StateCurious:
		// Look left and right depending on tick
		if (s.Tick/10)%2 == 0 {
			eyeL, eyeR = 'O', '.'
		} else {
			eyeL, eyeR = '.', 'O'
		}
		mouth = 'v'
	case StateIdle:
	default:
		// Blinking logic
		if s.Tick%20 == 0 || s.Tick%20 == 1 {
			eyeL, eyeR = '-', '-'
		} else {
			eyeL, eyeR = '•', '•'
		}
		mouth = 'v'
	}

	// Make sure face is drawn on the screen within bounds
	drawFace := func(x, y int, char rune) {
		if x >= 0 && x < width && y >= 0 && y < height {
			screen[y][x] = char
		}
	}

	drawFace(fcx-2, fcy, eyeL)
	drawFace(fcx+2, fcy, eyeR)
	drawFace(fcx, fcy+1, mouth)

	// Add cute blushing stars for Happy state
	if s.State == StateHappy {
		drawFace(fcx-4, fcy+1, '*')
		drawFace(fcx+4, fcy+1, '*')
	}

	// Build string
	var sb strings.Builder
	for i := 0; i < height; i++ {
		for _, r := range screen[i] {
			sb.WriteRune(r)
		}
		if i < height-1 {
			sb.WriteByte('\n')
		}
	}
	slimeArtStr := sb.String()

	// Dynamic coloring based on slime's current emotional state
	var slimeColor lipgloss.Style
	switch s.State {
	case StateSleeping:
		slimeColor = baseStyle.Copy().Foreground(MochaOverlay) // Slate/Muted gray
	case StateHappy:
		slimeColor = baseStyle.Copy().Foreground(Pink) // Frosted Pink
	case StateCurious:
		slimeColor = baseStyle.Copy().Foreground(Yellow) // Lemon Yellow
	case StateIdle:
	default:
		slimeColor = baseStyle.Copy().Foreground(Lavender) // Lavender Blue
	}

	slimeArt := slimeColor.Render(slimeArtStr)

	if s.SpeechBubble != "" {
		bubbleWidth := 22
		bubble := bubbleStyle.Render(
			fmt.Sprintf(" 💬 %s", wrapSlimeText(s.SpeechBubble, bubbleWidth)),
		)
		return bubble + "\n\n" + slimeArt
	}

	return "\n\n" + slimeArt
}

// Simple helper to wrap text to fit within a bubble
func wrapSlimeText(text string, limit int) string {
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
