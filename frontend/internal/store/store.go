package store

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"theforum/frontend/internal/fml"

	_ "modernc.org/sqlite"
)

type Entry struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

func Open(dataDir string) (*sql.DB, error) {
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return nil, err
	}

	path := filepath.Join(dataDir, "forum.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}
	if _, err := db.Exec(schemaSQL); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func Seed(db *sql.DB, samplePath string) error {
	count := 0
	if err := db.QueryRow(queryCountEntries).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	content, err := os.ReadFile(samplePath)
	if err != nil {
		return err
	}
	_, err = db.Exec(queryUpsertEntry, "entry-01", "Local Forum Sample", strings.TrimSpace(string(content)), time.Now().UTC().Format(time.RFC3339), time.Now().UTC().Format(time.RFC3339))
	return err
}

func Save(db *sql.DB, content string, id string) (Entry, error) {
	doc, err := fml.Render(content)
	if err != nil {
		return Entry{}, err
	}
	title := doc.Title
	if title == "" {
		title = "Untitled entry"
	}
	if id == "" {
		id = slug(title)
	}
	if id == "" {
		id = fmt.Sprintf("entry-%d", time.Now().UnixNano())
	}
	now := time.Now().UTC().Format(time.RFC3339)
	_, err = db.Exec(queryUpsertEntry, id, title, strings.TrimSpace(content), now, now)
	if err != nil {
		return Entry{}, err
	}
	return Entry{ID: id, Title: title, Content: strings.TrimSpace(content), CreatedAt: now, UpdatedAt: now}, nil
}

func List(db *sql.DB) ([]Entry, error) {
	rows, err := db.Query(queryListEntries)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	entries := make([]Entry, 0)
	for rows.Next() {
		var e Entry
		if err := rows.Scan(&e.ID, &e.Title, &e.Content, &e.CreatedAt, &e.UpdatedAt); err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}
	return entries, rows.Err()
}

func GetByID(db *sql.DB, id string) (Entry, error) {
	var e Entry
	err := db.QueryRow(queryGetEntryByID, id).Scan(&e.ID, &e.Title, &e.Content, &e.CreatedAt, &e.UpdatedAt)
	if err != nil {
		return Entry{}, err
	}
	return e, nil
}

func slug(input string) string {
	input = strings.TrimSpace(strings.ToLower(input))
	var b strings.Builder
	for _, r := range input {
		switch {
		case (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9'):
			b.WriteRune(r)
		case r == '-' || r == '_' || r == ' ':
			b.WriteRune('-')
		}
	}
	text := strings.Trim(b.String(), "-")
	if text == "" {
		return fmt.Sprintf("entry-%d", time.Now().UnixNano())
	}
	return text
}
