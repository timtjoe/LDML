CREATE TABLE IF NOT EXISTS entries (
	id TEXT PRIMARY KEY,
	title TEXT NOT NULL,
	content TEXT NOT NULL,
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS annotations (
	id TEXT PRIMARY KEY,
	entry_id TEXT NOT NULL,
	kind TEXT NOT NULL,
	type_name TEXT,
	target TEXT,
	content TEXT,
	created_at TEXT NOT NULL,
	FOREIGN KEY(entry_id) REFERENCES entries(id)
);
