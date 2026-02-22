package graph

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
)

type Node struct {
	ID         int64             `json:"id"`
	Kind       string            `json:"kind"`
	Name       string            `json:"name"`
	FQN        string            `json:"fqn"`
	Properties map[string]string `json:"properties,omitempty"`
	CreatedAt  string            `json:"created_at"`
	UpdatedAt  string            `json:"updated_at"`
}

func (s *Store) UpsertNode(kind, name, fqn string, properties map[string]string) (int64, error) {
	props, err := json.Marshal(properties)
	if err != nil {
		return 0, fmt.Errorf("marshal properties: %w", err)
	}
	res, err := s.db.Exec(`
		INSERT INTO nodes (kind, name, fqn, properties)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(fqn) DO UPDATE SET
			kind = excluded.kind,
			name = excluded.name,
			properties = excluded.properties,
			updated_at = datetime('now')
	`, kind, name, fqn, string(props))
	if err != nil {
		return 0, fmt.Errorf("upsert node: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return s.NodeIDByFQN(fqn)
	}
	if id == 0 {
		return s.NodeIDByFQN(fqn)
	}
	return id, nil
}

func (s *Store) NodeIDByFQN(fqn string) (int64, error) {
	var id int64
	err := s.db.QueryRow("SELECT id FROM nodes WHERE fqn = ?", fqn).Scan(&id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, fmt.Errorf("node not found: %s", fqn)
		}
		return 0, fmt.Errorf("lookup node by fqn %s: %w", fqn, err)
	}
	return id, nil
}

func (s *Store) GetNode(id int64) (*Node, error) {
	n := &Node{}
	var props string
	err := s.db.QueryRow("SELECT id, kind, name, fqn, properties, created_at, updated_at FROM nodes WHERE id = ?", id).
		Scan(&n.ID, &n.Kind, &n.Name, &n.FQN, &props, &n.CreatedAt, &n.UpdatedAt)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal([]byte(props), &n.Properties); err != nil {
		return nil, fmt.Errorf("decode properties: %w", err)
	}
	return n, nil
}

func (s *Store) DeleteNode(id int64) error {
	_, err := s.db.Exec("DELETE FROM nodes WHERE id = ?", id)
	return err
}

func (s *Store) DeleteNodeByFQN(fqn string) error {
	_, err := s.db.Exec("DELETE FROM nodes WHERE fqn = ?", fqn)
	return err
}

func (s *Store) DeleteNodesByFQNPrefix(prefix string) error {
	_, err := s.db.Exec("DELETE FROM nodes WHERE fqn LIKE ?", prefix+"%")
	return err
}

func scanNodes(rows *sql.Rows) ([]Node, error) {
	var nodes []Node
	for rows.Next() {
		var n Node
		var props string
		if err := rows.Scan(&n.ID, &n.Kind, &n.Name, &n.FQN, &props, &n.CreatedAt, &n.UpdatedAt); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(props), &n.Properties); err != nil {
			return nil, fmt.Errorf("decode properties: %w", err)
		}
		nodes = append(nodes, n)
	}
	return nodes, rows.Err()
}
