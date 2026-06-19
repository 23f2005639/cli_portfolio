package tui

import (
	"fmt"
	"math"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// DonutState represents the behavior/emotion of the interactive donut
type DonutState string

const (
	StateIdle     DonutState = "idle"
	StateSleeping DonutState = "sleeping"
	StateHappy    DonutState = "happy"
	StateCurious  DonutState = "curious"
)

// Donut contains the state of the animated ASCII donut pet
type Donut struct {
	State        DonutState
	AngleA       float64
	AngleB       float64
	SpeechBubble string
	TicksLeft    int // ticks for speech bubble to persist
}

// NewDonut initializes a new donut pet
func NewDonut() *Donut {
	return &Donut{
		State:        StateIdle,
		AngleA:       0.0,
		AngleB:       0.0,
		SpeechBubble: "Hello! Mmm, donuts...",
		TicksLeft:    8,
	}
}

// Update handles speech bubble countdown
func (d *Donut) Update() {
	if d.TicksLeft > 0 {
		d.TicksLeft--
		if d.TicksLeft == 0 {
			d.SpeechBubble = ""
		}
	}
}

// UpdateAngles ticks the rotation animation frame
func (d *Donut) UpdateAngles() {
	switch d.State {
	case StateSleeping:
		// Sleep: very slow, gentle spin
		d.AngleA += 0.015
		d.AngleB += 0.005
	case StateHappy:
		// Happy: rapid spin!
		d.AngleA += 0.15
		d.AngleB += 0.08
	case StateCurious:
		// Curious: wobble / alternate direction
		d.AngleA += 0.08
		d.AngleB -= 0.04
	case StateIdle:
	default:
		// Idle: normal smooth spin
		d.AngleA += 0.05
		d.AngleB += 0.02
	}
}

// SetState updates the donut's mood and sets a new speech line
func (d *Donut) SetState(state DonutState, speech string) {
	d.State = state
	d.SpeechBubble = speech
	if speech != "" {
		d.TicksLeft = 6 // keep speech bubble for 6 ticks (~3 seconds)
	} else {
		d.TicksLeft = 0
	}
}

// Render the 3D ASCII donut based on the current state and angles
func (d *Donut) Render(baseStyle lipgloss.Style, bubbleStyle lipgloss.Style) string {
	width := 28
	height := 10

	R1 := 0.9
	R2 := 2.0
	K2 := 5.0
	
	// Scaling factor tuned for 10x28 mini box
	K1 := float64(height) * K2 * 0.45 / (R1 + R2)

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

	cosA, sinA := math.Cos(d.AngleA), math.Sin(d.AngleA)
	cosB, sinB := math.Cos(d.AngleB), math.Sin(d.AngleB)

	thetaStep := 0.15
	phiStep := 0.05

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
						
						// Customize character set or density depending on state
						chars := ".,-~:;=!*#$@"
						if d.State == StateHappy {
							// Fun interactive sprinkles/stars
							chars = ".:;*#$@*#$@*"
						}
						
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

	// Build the ASCII art string
	var lines []string
	for i := 0; i < height; i++ {
		lines = append(lines, string(screen[i]))
	}
	donutArtStr := strings.Join(lines, "\n")

	// Dynamic coloring based on donut's current emotional state
	var donutColor lipgloss.Style
	switch d.State {
	case StateSleeping:
		donutColor = baseStyle.Copy().Foreground(MochaOverlay) // Slate/Muted gray
	case StateHappy:
		donutColor = baseStyle.Copy().Foreground(Pink) // Frosted Pink
	case StateCurious:
		donutColor = baseStyle.Copy().Foreground(Yellow) // Lemon Yellow
	case StateIdle:
	default:
		donutColor = baseStyle.Copy().Foreground(Lavender) // Lavender Blue
	}

	donutArt := donutColor.Render(donutArtStr)

	if d.SpeechBubble != "" {
		bubbleWidth := 22
		bubble := bubbleStyle.Render(
			fmt.Sprintf(" 🍩 %s", wrapDonutText(d.SpeechBubble, bubbleWidth)),
		)
		return bubble + "\n\n" + donutArt
	}

	return "\n\n" + donutArt
}

// Simple helper to wrap text to fit within a bubble
func wrapDonutText(text string, limit int) string {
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
