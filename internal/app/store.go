package app

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	_ "modernc.org/sqlite"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type Object map[string]any
type Resource struct {
	ID        string `json:"id"`
	Kind      string `json:"kind"`
	Version   int64  `json:"version"`
	UpdatedAt string `json:"updated_at"`
	Data      Object `json:"data"`
}
type Event struct {
	Sequence int64  `json:"sequence"`
	JobID    string `json:"job_id"`
	Type     string `json:"type"`
	Time     string `json:"time"`
	Data     any    `json:"data"`
}

type SourceFetchRecord struct {
	Seq              int64    `json:"seq"`
	SourceID         string   `json:"source_id"`
	CheckedAt        string   `json:"checked_at"`
	Origin           string   `json:"origin"`
	Status           string   `json:"status"`
	URL              string   `json:"url,omitempty"`
	NormalizedModels int      `json:"normalized_models"`
	Evidence         []Object `json:"evidence,omitempty"`
	Errors           []string `json:"errors,omitempty"`
}

var ErrConflict = errors.New("资源版本冲突，请刷新后重试")
var ErrNotFound = errors.New("未找到目标资源")

type Store struct {
	db     *sql.DB
	cipher cipher.AEAD
	mu     sync.Mutex
}

func now() string                     { return time.Now().UTC().Format(time.RFC3339Nano) }
func newID() string                   { b := make([]byte, 16); _, _ = rand.Read(b); return hex.EncodeToString(b) }
func encoded(v any) string            { b, _ := json.Marshal(v); return string(b) }
func str(m Object, k string) string   { v, _ := m[k].(string); return v }
func boolean(m Object, k string) bool { v, _ := m[k].(bool); return v }
func integer(m Object, k string) int64 {
	switch v := m[k].(type) {
	case float64:
		return int64(v)
	case json.Number:
		n, _ := v.Int64()
		return n
	case int64:
		return v
	case int:
		return int64(v)
	}
	return 0
}
func array(m Object, k string) []any {
	switch v := m[k].(type) {
	case []any:
		return v
	case []Object:
		out := make([]any, len(v))
		for i, x := range v {
			out[i] = map[string]any(x)
		}
		return out
	case []string:
		out := make([]any, len(v))
		for i, x := range v {
			out[i] = x
		}
		return out
	case []int:
		out := make([]any, len(v))
		for i, x := range v {
			out[i] = x
		}
		return out
	case [][]string:
		out := make([]any, len(v))
		for i, pair := range v {
			row := make([]any, len(pair))
			for j, x := range pair {
				row[j] = x
			}
			out[i] = row
		}
		return out
	case []map[string]string:
		out := make([]any, len(v))
		for i, x := range v {
			m := make(map[string]any, len(x))
			for mk, mv := range x {
				m[mk] = mv
			}
			out[i] = m
		}
		return out
	case []map[string]any:
		out := make([]any, len(v))
		for i, x := range v {
			out[i] = x
		}
		return out
	}
	return nil
}
func object(m Object, k string) Object {
	switch v := m[k].(type) {
	case map[string]any:
		return Object(v)
	case Object:
		return v
	}
	return Object{}
}
func clone(m Object) Object { var n Object; _ = json.Unmarshal([]byte(encoded(m)), &n); return n }
func openStore(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	keyPath := filepath.Join(dir, "vault.key")
	key, err := os.ReadFile(keyPath)
	if os.IsNotExist(err) {
		key = make([]byte, 32)
		if _, err = rand.Read(key); err != nil {
			return nil, err
		}
		f, e := os.OpenFile(keyPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if e != nil {
			return nil, e
		}
		_, err = f.Write(key)
		_ = f.Close()
	}
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", filepath.Join(dir, "manager.db"))
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`PRAGMA journal_mode=WAL; PRAGMA synchronous=NORMAL; PRAGMA busy_timeout=5000; PRAGMA cache_size=-8000; PRAGMA temp_store=MEMORY; PRAGMA mmap_size=0;
 CREATE TABLE IF NOT EXISTS resources(kind TEXT NOT NULL,id TEXT NOT NULL,version INTEGER NOT NULL,updated_at TEXT NOT NULL,data TEXT NOT NULL,PRIMARY KEY(kind,id));
 CREATE TABLE IF NOT EXISTS history(seq INTEGER PRIMARY KEY AUTOINCREMENT,kind TEXT,id TEXT,version INTEGER,updated_at TEXT,data TEXT);
 CREATE TABLE IF NOT EXISTS events(seq INTEGER PRIMARY KEY AUTOINCREMENT,job_id TEXT NOT NULL,type TEXT NOT NULL,time TEXT NOT NULL,data TEXT NOT NULL);
 CREATE INDEX IF NOT EXISTS events_job ON events(job_id,seq);
 CREATE TABLE IF NOT EXISTS secrets(ref TEXT PRIMARY KEY,value BLOB NOT NULL);
 CREATE TABLE IF NOT EXISTS evidence(id TEXT PRIMARY KEY,url TEXT NOT NULL,sha256 TEXT NOT NULL,checked_at TEXT NOT NULL,content_type TEXT,body BLOB NOT NULL);
 CREATE TABLE IF NOT EXISTS source_fetch_history(seq INTEGER PRIMARY KEY AUTOINCREMENT,source_id TEXT NOT NULL,checked_at TEXT NOT NULL,origin TEXT NOT NULL,status TEXT NOT NULL,url TEXT NOT NULL DEFAULT '',normalized_models INTEGER NOT NULL DEFAULT 0,evidence_id TEXT NOT NULL DEFAULT '',evidence_bytes INTEGER NOT NULL DEFAULT 0,content_type TEXT NOT NULL DEFAULT '',evidence_json TEXT NOT NULL DEFAULT '[]',errors_json TEXT NOT NULL DEFAULT '[]');
 CREATE INDEX IF NOT EXISTS idx_source_fetch_history ON source_fetch_history(source_id,seq DESC);`)
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	return &Store{db: db, cipher: gcm}, nil
}
func (s *Store) Get(kind, id string) (Resource, error) {
	var r Resource
	var raw string
	err := s.db.QueryRow("SELECT kind,id,version,updated_at,data FROM resources WHERE kind=? AND id=?", kind, id).Scan(&r.Kind, &r.ID, &r.Version, &r.UpdatedAt, &raw)
	if err == sql.ErrNoRows {
		return r, ErrNotFound
	}
	if err != nil {
		return r, err
	}
	err = json.Unmarshal([]byte(raw), &r.Data)
	return r, err
}
func (s *Store) List(kind string) ([]Resource, error) {
	rows, err := s.db.Query("SELECT kind,id,version,updated_at,data FROM resources WHERE kind=? ORDER BY updated_at DESC,id", kind)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Resource{}
	for rows.Next() {
		var r Resource
		var raw string
		if err = rows.Scan(&r.Kind, &r.ID, &r.Version, &r.UpdatedAt, &raw); err != nil {
			return nil, err
		}
		if err = json.Unmarshal([]byte(raw), &r.Data); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
func (s *Store) Put(kind, id string, data Object, expected int64) (Resource, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	tx, err := s.db.Begin()
	if err != nil {
		return Resource{}, err
	}
	defer tx.Rollback()
	var version int64
	err = tx.QueryRow("SELECT version FROM resources WHERE kind=? AND id=?", kind, id).Scan(&version)
	if err != nil && err != sql.ErrNoRows {
		return Resource{}, err
	}
	if version != expected {
		return Resource{}, ErrConflict
	}
	r := Resource{ID: id, Kind: kind, Version: version + 1, UpdatedAt: now(), Data: data}
	raw := encoded(data)
	_, err = tx.Exec("INSERT INTO resources(kind,id,version,updated_at,data) VALUES(?,?,?,?,?) ON CONFLICT(kind,id) DO UPDATE SET version=excluded.version,updated_at=excluded.updated_at,data=excluded.data", kind, id, r.Version, r.UpdatedAt, raw)
	if err == nil {
		_, err = tx.Exec("INSERT INTO history(kind,id,version,updated_at,data) VALUES(?,?,?,?,?)", kind, id, r.Version, r.UpdatedAt, raw)
	}
	if err != nil {
		return Resource{}, err
	}
	return r, tx.Commit()
}
func (s *Store) Delete(kind, id string, expected int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	res, err := s.db.Exec("DELETE FROM resources WHERE kind=? AND id=? AND version=?", kind, id, expected)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrConflict
	}
	return nil
}
func (s *Store) Secret(ref string) (string, error) {
	var b []byte
	if err := s.db.QueryRow("SELECT value FROM secrets WHERE ref=?", ref).Scan(&b); err != nil {
		return "", err
	}
	if len(b) < s.cipher.NonceSize() {
		return "", errors.New("密文格式无效")
	}
	n := s.cipher.NonceSize()
	raw, err := s.cipher.Open(nil, b[:n], b[n:], []byte(ref))
	return string(raw), err
}
func (s *Store) SaveSecret(ref, value string) error {
	nonce := make([]byte, s.cipher.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return err
	}
	sealed := s.cipher.Seal(nonce, nonce, []byte(value), []byte(ref))
	_, err := s.db.Exec("INSERT INTO secrets(ref,value) VALUES(?,?) ON CONFLICT(ref) DO UPDATE SET value=excluded.value", ref, sealed)
	return err
}
func (s *Store) Redact(v any) any {
	raw := encoded(v)
	rows, err := s.db.Query("SELECT ref FROM secrets")
	if err != nil {
		return Object{"redacted": true}
	}
	refs := []string{}
	for rows.Next() {
		var ref string
		_ = rows.Scan(&ref)
		refs = append(refs, ref)
	}
	_ = rows.Close()
	for _, ref := range refs {
		if strings.HasPrefix(ref, "__web_") {
			continue
		}
		if secret, e := s.Secret(ref); e == nil && len(secret) > 3 {
			escaped := encoded(secret)
			raw = strings.ReplaceAll(raw, escaped[1:len(escaped)-1], "[REDACTED]")
		}
	}
	var out any
	_ = json.Unmarshal([]byte(raw), &out)
	return out
}
func (s *Store) Event(job, typ string, data any) (Event, error) {
	e := Event{JobID: job, Type: typ, Time: now(), Data: s.Redact(data)}
	res, err := s.db.Exec("INSERT INTO events(job_id,type,time,data) VALUES(?,?,?,?)", job, typ, e.Time, encoded(e.Data))
	if err != nil {
		return e, err
	}
	e.Sequence, err = res.LastInsertId()
	return e, err
}
func (s *Store) Events(job string, after int64, limit int) ([]Event, error) {
	if limit <= 0 || limit > 1000 {
		limit = 500
	}
	rows, err := s.db.Query("SELECT seq,job_id,type,time,data FROM events WHERE job_id=? AND seq>? ORDER BY seq LIMIT ?", job, after, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Event{}
	for rows.Next() {
		var e Event
		var raw string
		if err = rows.Scan(&e.Sequence, &e.JobID, &e.Type, &e.Time, &raw); err != nil {
			return nil, err
		}
		_ = json.Unmarshal([]byte(raw), &e.Data)
		out = append(out, e)
	}
	return out, rows.Err()
}
func (s *Store) History(kind, id string) ([]Resource, error) {
	rows, err := s.db.Query("SELECT version,updated_at,data FROM history WHERE kind=? AND id=? ORDER BY seq DESC", kind, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Resource{}
	for rows.Next() {
		r := Resource{ID: id, Kind: kind}
		var raw string
		_ = rows.Scan(&r.Version, &r.UpdatedAt, &raw)
		_ = json.Unmarshal([]byte(raw), &r.Data)
		out = append(out, r)
	}
	return out, rows.Err()
}
func (s *Store) Recover() error {
	jobs, err := s.List("jobs")
	if err != nil {
		return err
	}
	for _, r := range jobs {
		if str(r.Data, "status") == "running" || str(r.Data, "status") == "cancelling" || str(r.Data, "status") == "queued" {
			r.Data["status"] = "interrupted"
			r.Data["error_code"] = "interrupted"
			r.Data["reason"] = "服务重启导致任务中断，重试前请先核对远端状态"
			if _, err = s.Put(r.Kind, r.ID, r.Data, r.Version); err != nil {
				return err
			}
		}
	}
	return nil
}
func (s *Store) Check(ctx context.Context) error {
	if err := s.db.PingContext(ctx); err != nil {
		return fmt.Errorf("database: %w", err)
	}
	return nil
}

// HasSourceFetchHistory reports whether source_fetch_history already has at least one record for sourceID.
func (s *Store) HasSourceFetchHistory(sourceID string) (bool, error) {
	var count int
	if err := s.db.QueryRow("SELECT COUNT(1) FROM source_fetch_history WHERE source_id=?", sourceID).Scan(&count); err != nil {
		return false, err
	}
	return count > 0, nil
}

// AppendSourceFetchHistory inserts a new source fetch snapshot without overwriting prior runs.
func (s *Store) AppendSourceFetchHistory(sourceID, checkedAt, origin, status, targetURL string, normalizedModels int, evidence []Object, errorsList []string) (SourceFetchRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var firstEvID, firstCT string
	var firstBytes int
	if len(evidence) > 0 {
		firstEvID = str(evidence[0], "id")
		firstCT = str(evidence[0], "content_type")
		firstBytes = int(integer(evidence[0], "bytes"))
	}
	if evidence == nil {
		evidence = []Object{}
	}
	if errorsList == nil {
		errorsList = []string{}
	}
	evJSON := encoded(evidence)
	errJSON := encoded(errorsList)
	res, err := s.db.Exec(
		`INSERT INTO source_fetch_history(source_id,checked_at,origin,status,url,normalized_models,evidence_id,evidence_bytes,content_type,evidence_json,errors_json)
		 VALUES(?,?,?,?,?,?,?,?,?,?,?)`,
		sourceID, checkedAt, origin, status, targetURL, normalizedModels, firstEvID, firstBytes, firstCT, evJSON, errJSON,
	)
	if err != nil {
		return SourceFetchRecord{}, err
	}
	seq, _ := res.LastInsertId()
	return SourceFetchRecord{
		Seq:              seq,
		SourceID:         sourceID,
		CheckedAt:        checkedAt,
		Origin:           origin,
		Status:           status,
		URL:              targetURL,
		NormalizedModels: normalizedModels,
		Evidence:         evidence,
		Errors:           errorsList,
	}, nil
}

// ListSourceFetchHistory returns the newest fetch records for sourceID ordered newest-first.
func (s *Store) ListSourceFetchHistory(sourceID string, limit int) ([]SourceFetchRecord, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := s.db.Query(
		`SELECT seq,source_id,checked_at,origin,status,url,normalized_models,evidence_json,errors_json
		 FROM source_fetch_history
		 WHERE source_id=?
		 ORDER BY seq DESC
		 LIMIT ?`,
		sourceID, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []SourceFetchRecord{}
	for rows.Next() {
		var rec SourceFetchRecord
		var evJSON, errJSON string
		if err = rows.Scan(&rec.Seq, &rec.SourceID, &rec.CheckedAt, &rec.Origin, &rec.Status, &rec.URL, &rec.NormalizedModels, &evJSON, &errJSON); err != nil {
			return nil, err
		}
		if evJSON != "" {
			_ = json.Unmarshal([]byte(evJSON), &rec.Evidence)
		}
		if errJSON != "" {
			_ = json.Unmarshal([]byte(errJSON), &rec.Errors)
		}
		out = append(out, rec)
	}
	return out, rows.Err()
}
