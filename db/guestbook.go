package db

import (
	"database/sql"
	"time"

	_ "modernc.org/sqlite"
)

// Entry represents a single guestbook message
type Entry struct {
	ID        int
	Username  string
	IPAddress string
	Message   string
	CreatedAt time.Time
}

// InitDB initializes the database and creates the guestbook table if it doesn't exist
func InitDB(dbPath string) (*sql.DB, error) {
	database, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}

	// Create table query
	query := `
	CREATE TABLE IF NOT EXISTS guestbook (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT NOT NULL,
		ip_address TEXT NOT NULL,
		message TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`

	_, err = database.Exec(query)
	if err != nil {
		database.Close()
		return nil, err
	}

	return database, nil
}

// AddEntry adds a new message to the guestbook
func AddEntry(database *sql.DB, username, ipAddress, message string) error {
	query := `INSERT INTO guestbook (username, ip_address, message, created_at) VALUES (?, ?, ?, ?)`
	_, err := database.Exec(query, username, ipAddress, message, time.Now())
	return err
}

// GetEntries retrieves the latest entries from the guestbook (newest first)
func GetEntries(database *sql.DB, limit int) ([]Entry, error) {
	query := `SELECT id, username, ip_address, message, created_at FROM guestbook ORDER BY created_at DESC LIMIT ?`
	rows, err := database.Query(query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []Entry
	for rows.Next() {
		var entry Entry
		var createdAt string
		err := rows.Scan(&entry.ID, &entry.Username, &entry.IPAddress, &entry.Message, &createdAt)
		if err != nil {
			return nil, err
		}
		
		// Parse the sqlite timestamp
		t, err := time.Parse("2006-01-02 15:04:05.999999999-07:00", createdAt)
		if err != nil {
			// Fallback: try parsing without timezone or other common formats
			t, err = time.Parse("2006-01-02T15:04:05.999999999Z07:00", createdAt)
			if err != nil {
				t, err = time.Parse(time.RFC3339, createdAt)
				if err != nil {
					// Fallback to current time if parsing fails
					t = time.Now()
				}
			}
		}
		entry.CreatedAt = t
		entries = append(entries, entry)
	}

	return entries, nil
}
