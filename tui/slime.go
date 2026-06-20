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
	
	// Base center height (floating in the middle-bottom)
	cyBase := float64(height) / 2.0 + 0.5

	// Custom wiggle frequency and amplitude based on state
	speed := 0.25
	amp := 0.10
	if s.State == StateHappy {
		speed = 0.4
		amp = 0.20
	} else if s.State == StateSleeping {
		speed = 0.08
		amp = 0.05
	}

	// Calculate squish factor using sine wave
	t := float64(s.Tick) * speed
	squish := math.Sin(t)
	
	// rx and ry (ellipse base radii)
	rx := 7.5 * (1.0 + amp*squish)
	ry := 3.6 * (1.0 - amp*squish)

	// Bouncing or floating offset
	floatOffset := 0.0
	if s.State == StateHappy {
		// Jump up and down (reduced vertical height to avoid clipping)
		bounce := math.Max(0.0, math.Sin(t))
		floatOffset = -bounce * 1.0
	} else if s.State == StateSleeping {
		// Slow shallow breathing float
		floatOffset = math.Sin(float64(s.Tick)*0.08) * 0.2 + 0.3
	} else {
		// Idle / Curious: gentle ghostly floating
		floatOffset = math.Sin(float64(s.Tick)*0.15) * 0.4
	}
	cy := cyBase + floatOffset

	// Wavy bottom skirt parameters
	waveAmp := 0.6
	waveFreq := 3.5

	// Draw body
	for y := 0; y < height; y++ {
		dy := float64(y) - cy
		
		// Don't draw beyond vertical radius bounds
		if dy < -ry || dy > ry+waveAmp {
			continue
		}

		// Tapering width based on Y (taper top to be narrow, bulbous bottom)
		taperFactor := 1.0
		if dy < 0 {
			taperFactor = 1.0 + 0.40*(dy/ry)
		} else {
			taperFactor = 1.0 - 0.10*(dy/ry)
		}
		rxY := rx * taperFactor

		for x := 0; x < width; x++ {
			dx := float64(x) - cx
			
			// Check horizontal radius
			if math.Abs(dx*0.5) > rxY {
				continue
			}

			// Add wiggling tails at the bottom
			yLimit := ry
			if dy >= 0 {
				phase := float64(s.Tick) * 0.2
				if s.State == StateSleeping {
					phase = float64(s.Tick) * 0.05
				}
				yLimit += math.Sin(waveFreq*(dx/rxY)+phase) * waveAmp
			}

			// Inside the body check
			if dy >= -ry && dy <= yLimit {
				normX := (dx * 0.5) / rxY
				normY := dy / ry
				if dy < 0 {
					normY = dy / (ry)
				} else {
					normY = dy / yLimit
				}
				dist := normX*normX + normY*normY

				if dist <= 1.0 {
					if dist <= 0.35 {
						screen[y][x] = '▒'
					} else if dist <= 0.85 {
						screen[y][x] = '░'
					} else {
						screen[y][x] = '.'
					}
				}
			}
		}
	}

	// Overlay Face relative to current center
	fcy := int(math.Round(cy))
	if fcy >= height {
		fcy = height - 1
	}
	fcx := int(math.Round(cx))

	var eyeL, eyeR rune = 'o', 'o'
	var mouth rune = 'v'

	switch s.State {
	case StateSleeping:
		eyeL, eyeR = '-', '-'
		mouth = 'o'
	case StateHappy:
		eyeL, eyeR = '^', '^'
		mouth = 'D'
	case StateCurious:
		if (s.Tick/10)%2 == 0 {
			eyeL, eyeR = 'O', '.'
		} else {
			eyeL, eyeR = '.', 'O'
		}
		mouth = 'v'
	case StateIdle:
	default:
		if s.Tick%20 == 0 || s.Tick%20 == 1 {
			eyeL, eyeR = '-', '-'
		} else {
			eyeL, eyeR = 'o', 'o'
		}
		mouth = 'v'
	}

	// Robust face drawer: ensures face features are drawn strictly inside non-empty body pixels
	drawFace := func(x, y int, char rune, direction int) {
		if x >= 0 && x < width {
			if direction == -1 { // search up
				for y >= 0 && screen[y][x] == ' ' {
					y--
				}
			} else if direction == 1 { // search down
				for y < height && screen[y][x] == ' ' {
					y++
				}
			}
			if y >= 0 && y < height && screen[y][x] != ' ' {
				screen[y][x] = char
			}
		}
	}

	// Draw eyes and mouth, keeping them bound to the body
	drawFace(fcx-2, fcy, eyeL, 0)
	drawFace(fcx+2, fcy, eyeR, 0)
	drawFace(fcx, fcy+1, mouth, -1) // shift mouth up if it goes outside

	// Add cute blushing stars/flowers for Happy state
	if s.State == StateHappy {
		drawFace(fcx-4, fcy+1, '*', -1)
		drawFace(fcx+4, fcy+1, '*', -1)
	}

	// Add floating particles around the slime ghost
	for i := 0; i < 4; i++ {
		// Unique offset and horizontal sway for each particle
		px := cx + math.Sin(float64(s.Tick+i*8)*0.15)*4.0 + float64(i*6-9)
		py := float64(height) - math.Mod(float64(s.Tick+i*12)*0.25, float64(height))
		
		iy := int(py)
		ix := int(px)
		if iy >= 0 && iy < height && ix >= 0 && ix < width {
			if screen[iy][ix] == ' ' {
				char := '.'
				if i%3 == 1 {
					char = '+'
				} else if i%3 == 2 {
					char = '*'
				}
				screen[iy][ix] = rune(char)
			}
		}
	}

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

	faceColor := lipgloss.NewStyle().Foreground(MochaText).Bold(true).Background(MochaBase)
	particleColor := lipgloss.NewStyle().Foreground(Sapphire).Background(MochaBase)
	blushColor := lipgloss.NewStyle().Foreground(Pink).Bold(true).Background(MochaBase)
	spaceStyle := lipgloss.NewStyle().Background(MochaBase)

	// Build string character-by-character styling
	var sb strings.Builder
	for i := 0; i < height; i++ {
		for _, r := range screen[i] {
			switch r {
			case ' ', '\t':
				sb.WriteString(spaceStyle.Render(string(r)))
			case '▒', '░', '.':
				sb.WriteString(slimeColor.Render(string(r)))
			case '●', 'v', 'D', '^', '-', 'o':
				sb.WriteString(faceColor.Render(string(r)))
			case '✿':
				sb.WriteString(blushColor.Render(string(r)))
			case '°', '✧', '✦':
				sb.WriteString(particleColor.Render(string(r)))
			default:
				sb.WriteString(slimeColor.Render(string(r)))
			}
		}
		if i < height-1 {
			sb.WriteByte('\n')
		}
	}
	slimeArt := sb.String()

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
