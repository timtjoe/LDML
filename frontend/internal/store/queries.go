package store

import _ "embed"

//go:embed schema.sql
var schemaSQL string

const (
	queryCountEntries = `SELECT COUNT(*) FROM entries`

	queryUpsertEntry = `
		INSERT INTO entries (id, title, content, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET title = excluded.title, content = excluded.content, updated_at = excluded.updated_at
	`

	queryListEntries = `SELECT id, title, content, created_at, updated_at FROM entries ORDER BY updated_at DESC`

	queryGetEntryByID = `SELECT id, title, content, created_at, updated_at FROM entries WHERE id = ?`
)
