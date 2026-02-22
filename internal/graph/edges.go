package graph

import (
	"encoding/json"
	"fmt"
)

type Edge struct {
	ID         int64             `json:"id"`
	SourceID   int64             `json:"source_id"`
	TargetID   int64             `json:"target_id"`
	Kind       string            `json:"kind"`
	Properties map[string]string `json:"properties,omitempty"`
	CreatedAt  string            `json:"created_at"`
}

func (s *Store) UpsertEdge(sourceID, targetID int64, kind string, properties map[string]string) error {
	props, err := json.Marshal(properties)
	if err != nil {
		return fmt.Errorf("marshal properties: %w", err)
	}
	_, err = s.db.Exec(`
		INSERT INTO edges (source_id, target_id, kind, properties)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(source_id, target_id, kind) DO UPDATE SET
			properties = excluded.properties
	`, sourceID, targetID, kind, string(props))
	if err != nil {
		return fmt.Errorf("upsert edge: %w", err)
	}
	return nil
}

func (s *Store) DeleteEdgesBySource(sourceID int64) error {
	_, err := s.db.Exec("DELETE FROM edges WHERE source_id = ?", sourceID)
	return err
}
