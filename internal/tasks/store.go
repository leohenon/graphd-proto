package tasks

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/google/uuid"
)

type Task struct {
	ID           string   `json:"id"`
	Title        string   `json:"title"`
	Description  string   `json:"description"`
	Status       string   `json:"status"`
	Priority     int      `json:"priority"`
	ParentID     string   `json:"parent_id,omitempty"`
	Dependencies []string `json:"dependencies,omitempty"`
	CreatedAt    string   `json:"created_at"`
	UpdatedAt    string   `json:"updated_at"`
}

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) Create(title, description string, priority int, parentID string) (*Task, error) {
	id := uuid.New().String()
	var parent *string
	if parentID != "" {
		parent = &parentID
	}
	_, err := s.db.Exec(`
		INSERT INTO tasks (id, title, description, priority, parent_id)
		VALUES (?, ?, ?, ?, ?)
	`, id, title, description, priority, parent)
	if err != nil {
		return nil, fmt.Errorf("create task: %w", err)
	}
	return s.Get(id)
}

func (s *Store) Get(id string) (*Task, error) {
	t := &Task{}
	var parentID sql.NullString
	err := s.db.QueryRow(`
		SELECT id, title, description, status, priority, parent_id, created_at, updated_at
		FROM tasks WHERE id = ?
	`, id).Scan(&t.ID, &t.Title, &t.Description, &t.Status, &t.Priority, &parentID, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("task not found: %s", id)
	}
	if parentID.Valid {
		t.ParentID = parentID.String
	}

	rows, err := s.db.Query("SELECT depends_on FROM task_dependencies WHERE task_id = ?", id)
	if err != nil {
		return t, nil
	}
	defer rows.Close()
	for rows.Next() {
		var dep string
		if err := rows.Scan(&dep); err != nil {
			return nil, err
		}
		t.Dependencies = append(t.Dependencies, dep)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return t, nil
}

func (s *Store) Update(id string, title, description, status *string, priority *int) (*Task, error) {
	set := make([]string, 0, 5)
	args := make([]any, 0, 6)
	if title != nil {
		set = append(set, "title = ?")
		args = append(args, *title)
	}
	if description != nil {
		set = append(set, "description = ?")
		args = append(args, *description)
	}
	if status != nil {
		set = append(set, "status = ?")
		args = append(args, *status)
	}
	if priority != nil {
		set = append(set, "priority = ?")
		args = append(args, *priority)
	}
	if len(set) == 0 {
		return s.Get(id)
	}
	set = append(set, "updated_at = datetime('now')")
	args = append(args, id)

	query := "UPDATE tasks SET " + strings.Join(set, ", ") + " WHERE id = ?"
	res, err := s.db.Exec(query, args...)
	if err != nil {
		return nil, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, fmt.Errorf("task not found: %s", id)
	}

	return s.Get(id)
}

func (s *Store) Delete(id string) error {
	res, err := s.db.Exec("DELETE FROM tasks WHERE id = ?", id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("task not found: %s", id)
	}
	return nil
}

func (s *Store) List(status string) ([]Task, error) {
	var rows *sql.Rows
	var err error
	if status != "" {
		rows, err = s.db.Query(`
			SELECT id, title, description, status, priority, parent_id, created_at, updated_at
			FROM tasks WHERE status = ? ORDER BY priority DESC, created_at
		`, status)
	} else {
		rows, err = s.db.Query(`
			SELECT id, title, description, status, priority, parent_id, created_at, updated_at
			FROM tasks ORDER BY priority DESC, created_at
		`)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []Task
	for rows.Next() {
		var t Task
		var parentID sql.NullString
		if err := rows.Scan(&t.ID, &t.Title, &t.Description, &t.Status, &t.Priority, &parentID, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		if parentID.Valid {
			t.ParentID = parentID.String
		}
		tasks = append(tasks, t)
	}
	return tasks, rows.Err()
}
