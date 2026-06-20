package main

import (
	"context"
	"crypto/md5"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/charmbracelet/lipgloss"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/wish"
	"github.com/charmbracelet/wish/bubbletea"
	"github.com/charmbracelet/wish/logging"
	"github.com/charmbracelet/ssh"
	"github.com/muesli/termenv"
	"ssh-portfolio/db"
	"ssh-portfolio/tui"
)

const (
	host = "0.0.0.0"
	port = 2222
)

func main() {
	// Force TrueColor color profile and dark background globally for Lipgloss
	lipgloss.SetColorProfile(termenv.TrueColor)
	lipgloss.SetHasDarkBackground(true)

	// Create directories for data and keys
	err := os.MkdirAll("data", 0755)
	if err != nil {
		log.Fatalf("failed to create data directory: %v", err)
	}

	// Initialize SQLite Database
	dbPath := filepath.Join("data", "guestbook.db")
	dbConn, err := db.InitDB(dbPath)
	if err != nil {
		log.Fatalf("failed to initialize database: %v", err)
	}
	defer dbConn.Close()

	// SSH Host Key setup
	keyPath := filepath.Join("data", "term_host_key")

	// Create SSH Server with Wish
	s, err := wish.NewServer(
		wish.WithAddress(fmt.Sprintf("%s:%d", host, port)),
		wish.WithHostKeyPath(keyPath),
		wish.WithMiddleware(
			bubbletea.Middleware(func(s ssh.Session) (tea.Model, []tea.ProgramOption) {
				// Get SSH details
				user := s.User()
				ip, _, _ := net.SplitHostPort(s.RemoteAddr().String())
				
				// Compute key fingerprint if key auth was used
				fingerprint := "none"
				pubKey := s.PublicKey()
				if pubKey != nil {
					hash := md5.Sum(pubKey.Marshal())
					fingerprint = fmt.Sprintf("MD5:%x", hash)
				}

				// Attempt Github username lookup based on the key
				githubUser := ""
				if pubKey != nil {
					// We can do a quick check in background, but to keep the SSH connection prompt responsive,
					// we can run a quick query. Note: we might not find it, which is fine.
					githubUser = resolveGithubUser(pubKey)
				}

				// Return our model and options for full screen PTY
				model := tui.NewModel(dbConn, user, ip, fingerprint, githubUser)
				return model, []tea.ProgramOption{tea.WithAltScreen()}
			}),
			logging.Middleware(),
		),
	)
	if err != nil {
		log.Fatalln("Could not start server", err)
	}

	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)
	log.Printf("Starting SSH server on %s:%d", host, port)
	
	// Dynamically load GitHub repositories in the background
	go func() {
		log.Println("fetching github repos dynamically...")
		repos := fetchGithubRepos("23f2005639")
		if len(repos) > 0 {
			tui.ProjectsList = repos
			log.Printf("successfully loaded %d repositories from github", len(repos))
		}
	}()

	go func() {
		if err = s.ListenAndServe(); err != nil && !errors.Is(err, ssh.ErrServerClosed) {
			log.Fatalln("Could not start server listener", err)
		}
	}()

	<-done
	log.Println("Stopping SSH server...")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := s.Shutdown(ctx); err != nil && !errors.Is(err, ssh.ErrServerClosed) {
		log.Fatalln("Could not stop server gracefully", err)
	}
}

// resolveGithubUser resolves a github username by checking public keys if possible.
func resolveGithubUser(pubKey ssh.PublicKey) string {
	return ""
}

type GHRepo struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	HTMLURL     string `json:"html_url"`
	Language    string `json:"language"`
	Fork        bool   `json:"fork"`
}

func fetchGithubRepos(username string) []tui.Project {
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(fmt.Sprintf("https://api.github.com/users/%s/repos?sort=updated&per_page=100", username))
	if err != nil {
		log.Printf("failed to fetch github repos: %v", err)
		return nil
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Printf("github API returned status: %d", resp.StatusCode)
		return nil
	}

	var ghRepos []GHRepo
	if err := json.NewDecoder(resp.Body).Decode(&ghRepos); err != nil {
		log.Printf("failed to decode github repos: %v", err)
		return nil
	}

	var projects []tui.Project
	for _, r := range ghRepos {
		if r.Fork {
			continue
		}

		tech := fetchRepoLanguages(client, username, r.Name)
		if len(tech) == 0 {
			if r.Language != "" {
				tech = []string{r.Language}
			} else {
				tech = []string{"GitHub Project"}
			}
		}

		desc := r.Description
		if desc == "" {
			desc = "No description provided."
		}

		projects = append(projects, tui.Project{
			Title: r.Name,
			Desc:  desc,
			Tech:  tech,
			Link:  strings.TrimPrefix(r.HTMLURL, "https://"),
		})
	}
	return projects
}

// fetchRepoLanguages fetches the languages used in a repo and returns the top 3 by usage
func fetchRepoLanguages(client *http.Client, username, repoName string) []string {
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/languages", username, repoName)
	resp, err := client.Get(url)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil
	}

	var langMap map[string]int
	if err := json.NewDecoder(resp.Body).Decode(&langMap); err != nil {
		return nil
	}

	if len(langMap) == 0 {
		return nil
	}

	// Sort languages by byte count descending, pick top 3
	type langEntry struct {
		name  string
		bytes int
	}
	var entries []langEntry
	for name, bytes := range langMap {
		entries = append(entries, langEntry{name, bytes})
	}
	// Simple insertion sort (small N)
	for i := 1; i < len(entries); i++ {
		for j := i; j > 0 && entries[j].bytes > entries[j-1].bytes; j-- {
			entries[j], entries[j-1] = entries[j-1], entries[j]
		}
	}

	var result []string
	for i, e := range entries {
		if i >= 3 {
			break
		}
		result = append(result, e.name)
	}
	return result
}
