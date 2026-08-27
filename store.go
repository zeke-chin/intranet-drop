package main

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	_ "modernc.org/sqlite"
)

type Store struct {
	db  *sql.DB
	dir string
	mu  sync.Mutex
}

type Item struct {
	ID         string `json:"id"`
	Kind       string `json:"kind"`
	Title      string `json:"title"`
	Body       string `json:"body,omitempty"`
	Preview    string `json:"preview,omitempty"`
	Filename   string `json:"filename,omitempty"`
	Mime       string `json:"mime,omitempty"`
	Size       int64  `json:"size"`
	CreatedAt  int64  `json:"created_at"`
	ExpiresAt  int64  `json:"expires_at"`
	ExpireDays int    `json:"expire_days"`
}

func newID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b[:])
}

func OpenStore(dir string) (*Store, error) {
	if err := os.MkdirAll(filepath.Join(dir, "files"), 0o755); err != nil {
		return nil, err
	}
	dsn := filepath.Join(dir, "drop.db")
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	for _, pragma := range []string{
		"PRAGMA journal_mode=WAL",
		"PRAGMA busy_timeout=5000",
		"PRAGMA foreign_keys=ON",
		"PRAGMA synchronous=NORMAL",
	} {
		if _, err := db.Exec(pragma); err != nil {
			db.Close()
			return nil, fmt.Errorf("%s: %w", pragma, err)
		}
	}
	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS items (
			id          TEXT PRIMARY KEY,
			kind        TEXT NOT NULL,
			title       TEXT NOT NULL DEFAULT '',
			body        TEXT NOT NULL DEFAULT '',
			filename    TEXT NOT NULL DEFAULT '',
			mime        TEXT NOT NULL DEFAULT '',
			size        INTEGER NOT NULL DEFAULT 0,
			created_at  INTEGER NOT NULL,
			expires_at  INTEGER NOT NULL,
			expire_days INTEGER NOT NULL
		);
		CREATE INDEX IF NOT EXISTS items_created ON items(created_at DESC);
		CREATE INDEX IF NOT EXISTS items_expires ON items(expires_at);
		CREATE INDEX IF NOT EXISTS items_kind ON items(kind);
	`); err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db: db, dir: dir}, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) filePath(id string) string {
	return filepath.Join(s.dir, "files", id)
}

func titleFromText(body string) string {
	body = strings.TrimSpace(body)
	if body == "" {
		return "未命名"
	}
	line := body
	if i := strings.IndexAny(body, "\r\n"); i >= 0 {
		line = body[:i]
	}
	if utf8.RuneCountInString(line) > 40 {
		r := []rune(line)
		return string(r[:40]) + "…"
	}
	return line
}

func previewOf(body string) string {
	body = strings.TrimSpace(body)
	if utf8.RuneCountInString(body) <= 160 {
		return body
	}
	r := []rune(body)
	return string(r[:160]) + "…"
}

func (s *Store) CreateText(body string, expireDays int) (*Item, error) {
	if expireDays < 1 {
		expireDays = 1
	}
	if expireDays > 365 {
		expireDays = 365
	}
	now := time.Now().Unix()
	it := &Item{
		ID:         newID(),
		Kind:       "text",
		Title:      titleFromText(body),
		Body:       body,
		Size:       int64(len(body)),
		CreatedAt:  now,
		ExpiresAt:  now + int64(expireDays)*86400,
		ExpireDays: expireDays,
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := s.db.Exec(
		`INSERT INTO items(id,kind,title,body,filename,mime,size,created_at,expires_at,expire_days)
		 VALUES(?,?,?,?,?,?,?,?,?,?)`,
		it.ID, it.Kind, it.Title, it.Body, "", "", it.Size, it.CreatedAt, it.ExpiresAt, it.ExpireDays,
	)
	if err != nil {
		return nil, err
	}
	it.Preview = previewOf(it.Body)
	return it, nil
}

func sniffImage(filename, mime string) bool {
	m := strings.ToLower(mime)
	if strings.HasPrefix(m, "image/") && m != "image/svg+xml" {
		return true
	}
	switch strings.ToLower(filepath.Ext(filename)) {
	case ".jpg", ".jpeg", ".png", ".gif", ".webp", ".bmp", ".avif":
		return true
	}
	return false
}

func (s *Store) CreateFile(filename, mime string, expireDays int, r io.Reader, sizeHint int64) (*Item, error) {
	if expireDays < 1 {
		expireDays = 1
	}
	if expireDays > 365 {
		expireDays = 365
	}
	kind := "file"
	if sniffImage(filename, mime) {
		kind = "image"
	}
	id := newID()
	dest := s.filePath(id)
	f, err := os.Create(dest)
	if err != nil {
		return nil, err
	}
	n, copyErr := io.Copy(f, r)
	closeErr := f.Close()
	if copyErr != nil || closeErr != nil {
		os.Remove(dest)
		if copyErr != nil {
			return nil, copyErr
		}
		return nil, closeErr
	}
	if sizeHint > 0 && n == 0 {
		n = sizeHint
	}
	now := time.Now().Unix()
	it := &Item{
		ID:         id,
		Kind:       kind,
		Title:      filename,
		Filename:   filename,
		Mime:       mime,
		Size:       n,
		CreatedAt:  now,
		ExpiresAt:  now + int64(expireDays)*86400,
		ExpireDays: expireDays,
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err = s.db.Exec(
		`INSERT INTO items(id,kind,title,body,filename,mime,size,created_at,expires_at,expire_days)
		 VALUES(?,?,?,?,?,?,?,?,?,?)`,
		it.ID, it.Kind, it.Title, "", it.Filename, it.Mime, it.Size, it.CreatedAt, it.ExpiresAt, it.ExpireDays,
	)
	if err != nil {
		os.Remove(dest)
		return nil, err
	}
	return it, nil
}

func likePattern(q string) string {
	q = strings.ReplaceAll(q, `\`, `\\`)
	q = strings.ReplaceAll(q, `%`, `\%`)
	q = strings.ReplaceAll(q, `_`, `\_`)
	return "%" + q + "%"
}

func (s *Store) List(kind, sort, q string) ([]Item, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var b strings.Builder
	args := []any{}
	b.WriteString(`SELECT id,kind,title,body,filename,mime,size,created_at,expires_at,expire_days
		FROM items WHERE 1=1`)
	if kind == "text" || kind == "image" || kind == "file" {
		b.WriteString(` AND kind = ?`)
		args = append(args, kind)
	}
	if q = strings.TrimSpace(q); q != "" {
		b.WriteString(` AND (title LIKE ? ESCAPE '\' OR body LIKE ? ESCAPE '\')`)
		p := likePattern(q)
		args = append(args, p, p)
	}
	if sort == "expires" {
		b.WriteString(` ORDER BY expires_at ASC, created_at DESC`)
	} else {
		b.WriteString(` ORDER BY created_at DESC`)
	}
	rows, err := s.db.Query(b.String(), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Item, 0)
	for rows.Next() {
		var it Item
		if err := rows.Scan(&it.ID, &it.Kind, &it.Title, &it.Body, &it.Filename, &it.Mime, &it.Size, &it.CreatedAt, &it.ExpiresAt, &it.ExpireDays); err != nil {
			return nil, err
		}
		if it.Kind == "text" {
			it.Preview = previewOf(it.Body)
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

func (s *Store) Get(id string) (*Item, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	it := &Item{}
	err := s.db.QueryRow(
		`SELECT id,kind,title,body,filename,mime,size,created_at,expires_at,expire_days
		 FROM items WHERE id = ?`,
		id,
	).Scan(&it.ID, &it.Kind, &it.Title, &it.Body, &it.Filename, &it.Mime, &it.Size, &it.CreatedAt, &it.ExpiresAt, &it.ExpireDays)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return it, nil
}

func (s *Store) Delete(id string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	res, err := s.db.Exec(`DELETE FROM items WHERE id = ?`, id)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	_ = os.Remove(s.filePath(id))
	return n > 0, nil
}

func (s *Store) DiskUsage() (int64, error) {
	var total int64
	err := filepath.Walk(s.dir, func(_ string, info os.FileInfo, err error) error {
		if err != nil || info == nil || info.IsDir() {
			return nil
		}
		total += info.Size()
		return nil
	})
	return total, err
}

func (s *Store) Cleanup(quota int64) ([]string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	used, err := s.DiskUsage()
	if err != nil {
		return nil, err
	}
	if quota > 0 && used <= quota {
		return nil, nil
	}

	now := time.Now().Unix()
	rows, err := s.db.Query(`SELECT id FROM items WHERE expires_at <= ?`, now)
	if err != nil {
		return nil, err
	}
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, err
		}
		ids = append(ids, id)
	}
	rows.Close()
	if len(ids) == 0 {
		return nil, nil
	}
	for _, id := range ids {
		_ = os.Remove(s.filePath(id))
	}
	if _, err := s.db.Exec(`DELETE FROM items WHERE expires_at <= ?`, now); err != nil {
		return nil, err
	}
	return ids, nil
}
