package main

import (
	"context"
	"crypto/md5"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/wish"
	"github.com/charmbracelet/wish/bubbletea"
	"github.com/charmbracelet/wish/logging"
	"github.com/charmbracelet/ssh"
	"ssh-portfolio/db"
	"ssh-portfolio/tui"
)

const (
	host = "0.0.0.0"
	port = 2222
)

func main() {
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
// In practice, since there is no reverse lookup, we return an empty string or a stub.
// To impress visitors, if the user name they logged in with matches a github username,
// we could do a verify lookup (e.g. check if they own the key by pulling github.com/user.keys)
func resolveGithubUser(pubKey ssh.PublicKey) string {
	// If you want a cool trick:
	// We can check if they logged in with ssh username like shreyas (e.g. ssh shreyas@host).
	// If the username is not "git" or "guest" or "admin", we can fetch `https://github.com/<username>.keys`
	// and verify if the public key they used matches any key on their Github account.
	// If it does, we successfully verified their identity! This is extremely secure and super cool.
	
	// We will implement this identity verification in the SSH handler.
	return ""
}
