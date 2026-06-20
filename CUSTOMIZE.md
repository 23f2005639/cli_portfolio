# Customization Guide

This document explains how to fork this project and turn it into your own SSH portfolio. It is written to be usable both by humans and by AI coding agents. If you are an AI agent, follow the steps in order and apply the edits to each file as described.

---

## Step 0: Fork and Clone

```bash
git clone https://github.com/YOUR_USERNAME/cli_portfolio.git
cd cli_portfolio
```

---

## Step 1: Set Your GitHub Username

Open `main.go` and find the line inside the `main()` function where the GitHub username is passed to `fetchGithubRepos`. Replace the username string with your own GitHub username.

**File:** `main.go`

```go
// Change "23f2005639" to your GitHub username
repos := fetchGithubRepos("YOUR_GITHUB_USERNAME")
```

This fetches your public repositories (non-forks) at startup and populates the Projects tab with live data, including the top 3 languages per repo.

---

## Step 2: Update the About Me Section

Open `tui/sections.go` and find the `RenderAboutMe` function (starts around line 127).

### 2a. Bio Text

Find the `bioText` variable and replace it with your own introduction:

```go
bioText := "Your bio goes here. Describe who you are, what you do, and what you are passionate about."
```

### 2b. Currently Learning Items

Find the `learningItems` slice. Each entry is a pair of `[title, description]`. Replace with your own learning focus areas:

```go
learningItems := [][]string{
    {"Topic 1", "Short description of what you are learning"},
    {"Topic 2", "Short description of what you are learning"},
    {"Topic 3", "Short description of what you are learning"},
    {"Topic 4", "Short description of what you are learning"},
}
```

### 2c. Capability Matrix (Skills)

Find the `skills` slice. Each entry has a `Name`, `Category`, and `Percent` (0-100). Replace with your own skills:

```go
skills := []struct {
    Name     string
    Category string
    Percent  int
}{
    {"Skill Name", "Category", 85},
    {"Another Skill", "Category", 70},
    // Add as many as you want. They render in a two-column grid.
}
```

### 2d. Footer Status Text

Find the `footerText` variable near the bottom of `RenderAboutMe`:

```go
footerText := "Status: Your current focus or tagline"
```

---

## Step 3: Update Work Experience / Education

In the same file `tui/sections.go`, find the `WorkExperience` slice (a `[]Job`). Each job has:

- `Year` -- time range string (e.g., "2023 - PRES")
- `Role` -- your role or degree title
- `Company` -- organization or school name
- `Desc` -- slice of bullet-point strings

Replace the entries with your own:

```go
var WorkExperience = []Job{
    {
        Year:    "2024 - PRES",
        Role:    "Your Role",
        Company: "Your Company",
        Desc: []string{
            "What you did or are doing.",
            "Another achievement or responsibility.",
        },
    },
    // Add more entries as needed.
}
```

---

## Step 4: Update Contact Information

Find the `contactItems` slice inside the `RenderContact` function. Each entry is a pair of `[label, value]`:

```go
contactItems := [][]string{
    {"Github Profile", "github.com/YOUR_USERNAME"},
    {"LinkedIn", "linkedin.com/in/YOUR_PROFILE"},
    {"Email", "your@email.com"},
    {"Location", "Your City, Country"},
}
```

Also update the contact intro text and footer text within the same function.

---

## Step 5: Customize the Quiz (Optional)

Find the `QuizQuestions` slice. Each question has:

- `Text` -- the question string
- `Options` -- slice of 4 answer strings
- `Correct` -- zero-based index of the correct answer

Replace with questions relevant to your field:

```go
var QuizQuestions = []QuizQuestion{
    {
        Text: "Your question here?",
        Options: []string{
            "Option A",
            "Option B",
            "Option C",
            "Option D",
        },
        Correct: 1, // 0-indexed
    },
    // Add more questions.
}
```

---

## Step 6: Customize the Intro Screen Title

In `tui/sections.go`, find the `RenderIntro` function near the bottom. Look for the text strings rendered inside the welcome box:

```go
case 0:
    text := "YOUR NAME'S"
case 1:
    text := "CLI PORTFOLIO SERVER"
```

Replace these with your own name and tagline.

---

## Step 7: Update the Slime Mascot (Optional)

The animated slime is defined in `tui/slime.go`. It uses pixel-art frames rendered as colored blocks in the sidebar. You can:

- Change the colors by editing the `SlimeColors` map
- Modify the pixel frames in the `SlimeFrames` array
- Or remove the slime entirely by commenting out the slime rendering call in `model.go`

---

## Step 8: Update the Fallback Projects

The live GitHub fetch may fail if the API is rate-limited or if there is no network access. Find the `ProjectsList` variable in `tui/sections.go` and update the hardcoded fallback projects:

```go
var ProjectsList = []Project{
    {
        Title: "your-project",
        Desc:  "A short description of your project.",
        Tech:  []string{"Go", "Docker"},
        Link:  "github.com/YOUR_USERNAME/your-project",
    },
    // Add 2-3 fallback projects.
}
```

---

## Step 9: Change the Color Theme (Optional)

The theme is defined at the top of `tui/sections.go` using the Catppuccin Mocha palette. To switch to a different palette, update the color constants:

```go
var (
    MochaBase    = lipgloss.Color("#000000")   // Main background
    MochaMantle  = lipgloss.Color("#181825")   // Secondary background
    MochaCrust   = lipgloss.Color("#11111b")   // Badge text color
    MochaText    = lipgloss.Color("#cdd6f4")   // Primary text
    MochaSubtext = lipgloss.Color("#a6adc8")   // Secondary text
    MochaOverlay = lipgloss.Color("#585b70")   // Borders and muted elements

    Lavender     = lipgloss.Color("#b4befe")   // Badges
    Mauve        = lipgloss.Color("#cba6f7")   // Titles, selected items
    Sapphire     = lipgloss.Color("#74c7ec")   // Company names, accents
    Blue         = lipgloss.Color("#89b4fa")   // Links, contact values
    Green        = lipgloss.Color("#a6e3a1")   // Progress bars, success
    Yellow       = lipgloss.Color("#f9e2af")   // Learning items, years
    Pink         = lipgloss.Color("#f5c2e7")   // Accent (available)
)
```

Refer to catppuccin.com/palette for other palettes like Latte (light), Frappe, or Macchiato.

---

## Step 10: Build and Test

```bash
# Build locally
go build -o ssh-portfolio .
./ssh-portfolio

# Or use Docker
docker compose up -d --build

# Connect
ssh -p 2222 localhost
```

Navigate through all tabs to verify your changes look correct.

---

## Step 11: Deploy

Push your changes and deploy the Docker container to any VPS:

```bash
git add -A
git commit -m "personalize portfolio"
git push

# On your server:
docker compose up -d --build
```

Visitors can then connect with:

```bash
ssh -p 2222 your-server-ip
```

---

## File Reference

| File                  | What to edit                                            |
|-----------------------|---------------------------------------------------------|
| `main.go`             | GitHub username, server port                            |
| `tui/sections.go`     | Bio, skills, experience, contact, quiz, colors, intro   |
| `tui/slime.go`        | Mascot pixel art and colors                             |
| `tui/model.go`        | Tab names, keybindings, navigation logic                |
| `db/guestbook.go`     | Guestbook schema (usually no changes needed)            |
| `docker-compose.yml`  | Port mapping, environment variables                     |
| `Dockerfile`          | Build configuration (usually no changes needed)         |

---

## Tips for AI Agents

If you are an AI coding agent customizing this project for a user:

1. Start by reading `tui/sections.go` in full. All personal content lives there.
2. The file is ~1050 lines. The key functions to edit are:
   - `RenderAboutMe` (bio, learning items, skills)
   - `WorkExperience` variable (jobs/education)
   - `RenderContact` (contact info)
   - `QuizQuestions` variable (quiz content)
   - `ProjectsList` variable (fallback projects)
   - `RenderIntro` (welcome screen name)
3. Update `main.go` line with `fetchGithubRepos("USERNAME")` to set the GitHub username.
4. After all edits, run `go build .` to verify compilation, then `docker compose up -d --build` to deploy.
5. Do not modify the rendering logic or styles unless the user explicitly asks for design changes.
