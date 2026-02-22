package graph

import "database/sql"

func (s *Store) SymbolsInFile(fileFQN string) ([]Node, error) {
	rows, err := s.db.Query(`
		SELECT n.id, n.kind, n.name, n.fqn, n.properties, n.created_at, n.updated_at
		FROM nodes n
		JOIN edges e ON e.target_id = n.id
		JOIN nodes f ON f.id = e.source_id
		WHERE f.fqn = ? AND e.kind = 'contains'
	`, fileFQN)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanNodes(rows)
}

func (s *Store) FileImports(fileFQN string) ([]Node, error) {
	rows, err := s.db.Query(`
		SELECT n.id, n.kind, n.name, n.fqn, n.properties, n.created_at, n.updated_at
		FROM nodes n
		JOIN edges e ON e.target_id = n.id
		JOIN nodes f ON f.id = e.source_id
		WHERE f.fqn = ? AND e.kind = 'imports'
	`, fileFQN)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanNodes(rows)
}

func (s *Store) ImportersOf(moduleFQN string) ([]Node, error) {
	rows, err := s.db.Query(`
		SELECT n.id, n.kind, n.name, n.fqn, n.properties, n.created_at, n.updated_at
		FROM nodes n
		JOIN edges e ON e.source_id = n.id
		JOIN nodes t ON t.id = e.target_id
		WHERE t.fqn = ? AND e.kind = 'imports'
	`, moduleFQN)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanNodes(rows)
}

func (s *Store) SearchSymbol(name string, fuzzy bool) ([]Node, error) {
	var rows *sql.Rows
	var err error
	if fuzzy {
		rows, err = s.db.Query(`
			SELECT id, kind, name, fqn, properties, created_at, updated_at
			FROM nodes WHERE kind = 'symbol' AND name LIKE ?
			ORDER BY name LIMIT 50
		`, "%"+name+"%")
	} else {
		rows, err = s.db.Query(`
			SELECT id, kind, name, fqn, properties, created_at, updated_at
			FROM nodes WHERE kind = 'symbol' AND name = ?
			ORDER BY fqn
		`, name)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanNodes(rows)
}

func (s *Store) ListFiles(language string) ([]Node, error) {
	var rows *sql.Rows
	var err error
	if language != "" {
		rows, err = s.db.Query(`
			SELECT id, kind, name, fqn, properties, created_at, updated_at
			FROM nodes WHERE kind = 'file'
			AND json_extract(properties, '$.language') = ?
			ORDER BY fqn
		`, language)
	} else {
		rows, err = s.db.Query(`
			SELECT id, kind, name, fqn, properties, created_at, updated_at
			FROM nodes WHERE kind = 'file'
			ORDER BY fqn
		`)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanNodes(rows)
}

func (s *Store) Neighbors(nodeID int64, edgeKind string, direction string) ([]Node, error) {
	var query string
	var args []any

	switch direction {
	case "incoming":
		query = `
			SELECT n.id, n.kind, n.name, n.fqn, n.properties, n.created_at, n.updated_at
			FROM nodes n JOIN edges e ON e.source_id = n.id
			WHERE e.target_id = ?`
		args = append(args, nodeID)
	case "outgoing":
		query = `
			SELECT n.id, n.kind, n.name, n.fqn, n.properties, n.created_at, n.updated_at
			FROM nodes n JOIN edges e ON e.target_id = n.id
			WHERE e.source_id = ?`
		args = append(args, nodeID)
	default:
		query = `
			SELECT n.id, n.kind, n.name, n.fqn, n.properties, n.created_at, n.updated_at
			FROM nodes n JOIN edges e ON (e.target_id = n.id AND e.source_id = ?)
			   OR (e.source_id = n.id AND e.target_id = ?)
			WHERE 1 = 1`
		args = append(args, nodeID, nodeID)
	}

	if edgeKind != "" {
		if direction == "incoming" || direction == "outgoing" {
			query += " AND e.kind = ?"
		} else {
			query += " AND (e.kind = ?)"
		}
		args = append(args, edgeKind)
	}
	query += " ORDER BY n.fqn"

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanNodes(rows)
}

type IndexInfo struct {
	FileCount int    `json:"file_count"`
	LastIndex string `json:"last_indexed_at"`
}

func (s *Store) IndexStatus() (*IndexInfo, error) {
	info := &IndexInfo{}
	err := s.db.QueryRow(`
		SELECT COUNT(*), COALESCE(MAX(indexed_at), '')
		FROM index_metadata
	`).Scan(&info.FileCount, &info.LastIndex)
	if err != nil {
		return nil, err
	}
	return info, nil
}

func (s *Store) GetFileMetadata(filePath string) (modTime int64, hash string, err error) {
	err = s.db.QueryRow("SELECT mod_time, hash FROM index_metadata WHERE file_path = ?", filePath).
		Scan(&modTime, &hash)
	return
}

func (s *Store) SetFileMetadata(filePath string, modTime int64, hash string) error {
	_, err := s.db.Exec(`
		INSERT INTO index_metadata (file_path, mod_time, hash)
		VALUES (?, ?, ?)
		ON CONFLICT(file_path) DO UPDATE SET
			mod_time = excluded.mod_time,
			hash = excluded.hash,
			indexed_at = datetime('now')
	`, filePath, modTime, hash)
	return err
}

func (s *Store) DeleteFileMetadata(filePath string) error {
	_, err := s.db.Exec("DELETE FROM index_metadata WHERE file_path = ?", filePath)
	return err
}
