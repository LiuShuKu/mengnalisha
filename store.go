package main

import (
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

// Store 本地 SQLite：配置 / 项目 / 参考 / 输出 / Skills。全本地，不联网。
type Store struct {
	db *sql.DB
}

// Skill 能力模块（提示词片段），可启停、排序、增删。
type Skill struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Content   string `json:"content"`
	Enabled   bool   `json:"enabled"`
	SortOrder int    `json:"sortOrder"`
	Builtin   bool   `json:"builtin"`
}

// Project 一个工作项目。
type Project struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	CreatedAt   string `json:"createdAt"`
}

// Ref 一条参考资料。type: path（本地项目目录）/ html / text / image。
type Ref struct {
	ID        int64  `json:"id"`
	ProjectID int64  `json:"projectId"`
	Type      string `json:"type"`
	Name      string `json:"name"`
	Content   string `json:"content"` // path→目录；html/text→正文；image→dataURL
	Note      string `json:"note"`
	CreatedAt string `json:"createdAt"`
}

// Output 一次生成的归档。
type Output struct {
	ID          int64  `json:"id"`
	ProjectID   int64  `json:"projectId"`
	CreatedAt   string `json:"createdAt"`
	Title       string `json:"title"`
	Mode        string `json:"mode"` // result / skills / devdoc / designdoc
	InputText   string `json:"inputText"`
	ResultHTML  string `json:"resultHTML"`
	SummaryHTML string `json:"summaryHTML"`
}

func dbPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	appDir := filepath.Join(dir, "align-workbench")
	if err := os.MkdirAll(appDir, 0o755); err != nil {
		return "", err
	}
	return filepath.Join(appDir, "data.db"), nil
}

func openStore() (*Store, error) {
	p, err := dbPath()
	if err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", p)
	if err != nil {
		return nil, err
	}
	s := &Store{db: db}
	if err := s.init(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Store) init() error {
	_, err := s.db.Exec(`
		CREATE TABLE IF NOT EXISTS settings (
			key TEXT PRIMARY KEY, value TEXT NOT NULL
		);
		CREATE TABLE IF NOT EXISTS skills (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL, content TEXT NOT NULL,
			enabled INTEGER NOT NULL DEFAULT 1,
			sort_order INTEGER NOT NULL DEFAULT 0,
			builtin INTEGER NOT NULL DEFAULT 0
		);
		CREATE TABLE IF NOT EXISTS projects (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL, description TEXT, created_at TEXT NOT NULL
		);
		CREATE TABLE IF NOT EXISTS refs (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			project_id INTEGER NOT NULL,
			type TEXT NOT NULL, name TEXT, content TEXT, note TEXT, created_at TEXT NOT NULL
		);
		CREATE TABLE IF NOT EXISTS outputs (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			project_id INTEGER NOT NULL,
			created_at TEXT NOT NULL, title TEXT, mode TEXT,
			input_text TEXT, result_html TEXT, summary_html TEXT
		);
	`)
	if err != nil {
		return err
	}
	if err := s.seedSkills(); err != nil {
		return err
	}
	return s.seedDefaultProject()
}

// ---------- settings ----------

func (s *Store) GetSetting(key, def string) string {
	var v string
	if err := s.db.QueryRow(`SELECT value FROM settings WHERE key=?`, key).Scan(&v); err != nil {
		return def
	}
	return v
}

func (s *Store) SetSetting(key, value string) error {
	_, err := s.db.Exec(
		`INSERT INTO settings(key,value) VALUES(?,?) ON CONFLICT(key) DO UPDATE SET value=excluded.value`,
		key, value)
	return err
}

func (s *Store) LoadConfig() Config {
	cfg := defaultConfig()
	raw := s.GetSetting("config", "")
	if raw != "" {
		_ = json.Unmarshal([]byte(raw), &cfg)
	}
	return cfg
}

func (s *Store) SaveConfig(cfg Config) error {
	data, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	return s.SetSetting("config", string(data))
}

// ---------- skills ----------

func (s *Store) seedSkills() error {
	var n int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM skills`).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	for _, sk := range defaultSkills() {
		if _, err := s.db.Exec(
			`INSERT INTO skills(name,content,enabled,sort_order,builtin) VALUES(?,?,?,?,?)`,
			sk.Name, sk.Content, b2i(sk.Enabled), sk.SortOrder, b2i(sk.Builtin)); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) ListSkills() ([]Skill, error) {
	rows, err := s.db.Query(`SELECT id,name,content,enabled,sort_order,builtin FROM skills ORDER BY sort_order ASC, id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Skill
	for rows.Next() {
		var sk Skill
		var en, bi int
		if err := rows.Scan(&sk.ID, &sk.Name, &sk.Content, &en, &sk.SortOrder, &bi); err != nil {
			return nil, err
		}
		sk.Enabled, sk.Builtin = en != 0, bi != 0
		out = append(out, sk)
	}
	return out, rows.Err()
}

func (s *Store) UpsertSkill(sk Skill) (int64, error) {
	if sk.ID == 0 {
		var mx int
		_ = s.db.QueryRow(`SELECT COALESCE(MAX(sort_order),0) FROM skills`).Scan(&mx)
		res, err := s.db.Exec(`INSERT INTO skills(name,content,enabled,sort_order,builtin) VALUES(?,?,?,?,0)`,
			sk.Name, sk.Content, b2i(sk.Enabled), mx+1)
		if err != nil {
			return 0, err
		}
		return res.LastInsertId()
	}
	_, err := s.db.Exec(`UPDATE skills SET name=?,content=?,enabled=? WHERE id=?`,
		sk.Name, sk.Content, b2i(sk.Enabled), sk.ID)
	return sk.ID, err
}

func (s *Store) DeleteSkill(id int64) error {
	_, err := s.db.Exec(`DELETE FROM skills WHERE id=?`, id)
	return err
}

func (s *Store) ReorderSkills(ids []int64) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	for i, id := range ids {
		if _, err := tx.Exec(`UPDATE skills SET sort_order=? WHERE id=?`, i+1, id); err != nil {
			_ = tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) ResetPromptsAndSkills() error {
	if _, err := s.db.Exec(`DELETE FROM settings WHERE key='system_prompt'`); err != nil {
		return err
	}
	if _, err := s.db.Exec(`DELETE FROM skills`); err != nil {
		return err
	}
	return s.seedSkills()
}

// ---------- projects ----------

func (s *Store) seedDefaultProject() error {
	var n int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM projects`).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	_, err := s.db.Exec(`INSERT INTO projects(name,description,created_at) VALUES(?,?,?)`,
		"默认项目", "把你的本地项目/原型/资料作为参考，生成结果与总结。", nowStr())
	return err
}

func (s *Store) ListProjects() ([]Project, error) {
	rows, err := s.db.Query(`SELECT id,name,description,created_at FROM projects ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Project
	for rows.Next() {
		var p Project
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) CreateProject(name, desc string) (int64, error) {
	res, err := s.db.Exec(`INSERT INTO projects(name,description,created_at) VALUES(?,?,?)`, name, desc, nowStr())
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) UpdateProject(p Project) error {
	_, err := s.db.Exec(`UPDATE projects SET name=?,description=? WHERE id=?`, p.Name, p.Description, p.ID)
	return err
}

func (s *Store) DeleteProject(id int64) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	for _, q := range []string{
		`DELETE FROM refs WHERE project_id=?`,
		`DELETE FROM outputs WHERE project_id=?`,
		`DELETE FROM projects WHERE id=?`,
	} {
		if _, err := tx.Exec(q, id); err != nil {
			_ = tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}

// ---------- refs ----------

func (s *Store) ListRefs(projectID int64) ([]Ref, error) {
	rows, err := s.db.Query(`SELECT id,project_id,type,name,content,note,created_at FROM refs WHERE project_id=? ORDER BY id ASC`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Ref
	for rows.Next() {
		var r Ref
		if err := rows.Scan(&r.ID, &r.ProjectID, &r.Type, &r.Name, &r.Content, &r.Note, &r.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) AddRef(r Ref) (int64, error) {
	res, err := s.db.Exec(`INSERT INTO refs(project_id,type,name,content,note,created_at) VALUES(?,?,?,?,?,?)`,
		r.ProjectID, r.Type, r.Name, r.Content, r.Note, nowStr())
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) UpdateRefNote(id int64, note string) error {
	_, err := s.db.Exec(`UPDATE refs SET note=? WHERE id=?`, note, id)
	return err
}

func (s *Store) DeleteRef(id int64) error {
	_, err := s.db.Exec(`DELETE FROM refs WHERE id=?`, id)
	return err
}

// ---------- outputs ----------

func (s *Store) AddOutput(o Output) (int64, error) {
	res, err := s.db.Exec(
		`INSERT INTO outputs(project_id,created_at,title,mode,input_text,result_html,summary_html) VALUES(?,?,?,?,?,?,?)`,
		o.ProjectID, nowStr(), o.Title, o.Mode, o.InputText, o.ResultHTML, o.SummaryHTML)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) ListOutputs(projectID int64) ([]Output, error) {
	rows, err := s.db.Query(`SELECT id,project_id,created_at,title,mode FROM outputs WHERE project_id=? ORDER BY id DESC LIMIT 200`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Output
	for rows.Next() {
		var o Output
		if err := rows.Scan(&o.ID, &o.ProjectID, &o.CreatedAt, &o.Title, &o.Mode); err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

func (s *Store) GetOutput(id int64) (Output, error) {
	var o Output
	row := s.db.QueryRow(`SELECT id,project_id,created_at,title,mode,input_text,result_html,summary_html FROM outputs WHERE id=?`, id)
	err := row.Scan(&o.ID, &o.ProjectID, &o.CreatedAt, &o.Title, &o.Mode, &o.InputText, &o.ResultHTML, &o.SummaryHTML)
	return o, err
}

func (s *Store) DeleteOutput(id int64) error {
	_, err := s.db.Exec(`DELETE FROM outputs WHERE id=?`, id)
	return err
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}
