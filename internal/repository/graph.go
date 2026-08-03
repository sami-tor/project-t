package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// EntityRepo implements EntityRepository backed by PostgreSQL.
type EntityRepo struct {
	pool *pgxpool.Pool
}

var _ EntityRepository = (*EntityRepo)(nil)

// Upsert inserts a new entity or updates an existing one on conflict.
func (r *EntityRepo) Upsert(ctx context.Context, e *Entity) error {
	if e.ID == "" {
		return errors.New("repository: entity ID is required")
	}
	_, err := r.pool.Exec(ctx,
		`INSERT INTO entities (id, tenant_id, kind, value, label, metadata, first_seen, last_seen)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		 ON CONFLICT (tenant_id, kind, value) DO UPDATE SET
		    label = EXCLUDED.label,
		    metadata = EXCLUDED.metadata,
		    last_seen = EXCLUDED.last_seen`,
		e.ID, e.TenantID, e.Kind, e.Value, e.Label, e.Metadata, e.FirstSeen, e.LastSeen)
	if err != nil {
		return fmt.Errorf("repository: upsert entity: %w", err)
	}
	return nil
}

// GetByID retrieves an entity by its unique identifier.
func (r *EntityRepo) GetByID(ctx context.Context, id string) (*Entity, error) {
	e := &Entity{}
	err := r.pool.QueryRow(ctx,
		`SELECT id, tenant_id, kind, value, label, metadata, first_seen, last_seen
		 FROM entities WHERE id = $1`, id).
		Scan(&e.ID, &e.TenantID, &e.Kind, &e.Value, &e.Label, &e.Metadata, &e.FirstSeen, &e.LastSeen)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("repository: get entity by id: %w", err)
	}
	return e, nil
}

// GetByKindValue retrieves an entity by tenant ID, kind, and value.
func (r *EntityRepo) GetByKindValue(ctx context.Context, tenantID, kind, value string) (*Entity, error) {
	e := &Entity{}
	err := r.pool.QueryRow(ctx,
		`SELECT id, tenant_id, kind, value, label, metadata, first_seen, last_seen
		 FROM entities WHERE tenant_id = $1 AND kind = $2 AND value = $3`, tenantID, kind, value).
		Scan(&e.ID, &e.TenantID, &e.Kind, &e.Value, &e.Label, &e.Metadata, &e.FirstSeen, &e.LastSeen)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("repository: get entity by kind/value: %w", err)
	}
	return e, nil
}

// ListByTenant returns a paginated list of entities for the given tenant.
func (r *EntityRepo) ListByTenant(ctx context.Context, tenantID string, limit, offset int) ([]*Entity, error) {
	if limit <= 0 || limit > 100 {
		limit = 100
	}
	rows, err := r.pool.Query(ctx,
		`SELECT id, tenant_id, kind, value, label, metadata, first_seen, last_seen
		 FROM entities WHERE tenant_id = $1
		 ORDER BY last_seen DESC LIMIT $2 OFFSET $3`,
		tenantID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("repository: list entities: %w", err)
	}
	defer rows.Close()

	var entities []*Entity
	for rows.Next() {
		e := &Entity{}
		if err := rows.Scan(&e.ID, &e.TenantID, &e.Kind, &e.Value, &e.Label, &e.Metadata, &e.FirstSeen, &e.LastSeen); err != nil {
			return nil, fmt.Errorf("repository: scan entity: %w", err)
		}
		entities = append(entities, e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("repository: iterate entities: %w", err)
	}
	return entities, nil
}

// EdgeRepo implements EdgeRepository backed by PostgreSQL.
type EdgeRepo struct {
	pool *pgxpool.Pool
}

var _ EdgeRepository = (*EdgeRepo)(nil)

// Create inserts a new edge record into the database.
func (r *EdgeRepo) Create(ctx context.Context, e *Edge) error {
	if e.ID == "" {
		return errors.New("repository: edge ID is required")
	}
	_, err := r.pool.Exec(ctx,
		`INSERT INTO edges (id, tenant_id, from_kind, from_value, to_kind, to_value, type,
		    confidence, first_seen, last_seen, valid_from, valid_to, evidence_ids, metadata)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)`,
		e.ID, e.TenantID, e.FromKind, e.FromValue, e.ToKind, e.ToValue, e.Type,
		e.Confidence, e.FirstSeen, e.LastSeen, e.ValidFrom, e.ValidTo, e.EvidenceIDs, e.Metadata)
	if err != nil {
		return fmt.Errorf("repository: create edge: %w", err)
	}
	return nil
}

// GetByID retrieves an edge by its unique identifier.
func (r *EdgeRepo) GetByID(ctx context.Context, id string) (*Edge, error) {
	e := &Edge{}
	var validTo sql.NullTime
	err := r.pool.QueryRow(ctx,
		`SELECT id, tenant_id, from_kind, from_value, to_kind, to_value, type,
		    confidence, first_seen, last_seen, valid_from, valid_to, evidence_ids, metadata
		 FROM edges WHERE id = $1`, id).
		Scan(&e.ID, &e.TenantID, &e.FromKind, &e.FromValue, &e.ToKind, &e.ToValue, &e.Type,
			&e.Confidence, &e.FirstSeen, &e.LastSeen, &e.ValidFrom, &validTo, &e.EvidenceIDs, &e.Metadata)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("repository: get edge by id: %w", err)
	}
	if validTo.Valid {
		e.ValidTo = &validTo.Time
	}
	return e, nil
}

// ListFromEntity returns a paginated list of edges originating from the specified entity.
func (r *EdgeRepo) ListFromEntity(ctx context.Context, tenantID, kind, value string, limit, offset int) ([]*Edge, error) {
	if limit <= 0 || limit > 100 {
		limit = 100
	}
	rows, err := r.pool.Query(ctx,
		`SELECT id, tenant_id, from_kind, from_value, to_kind, to_value, type,
		    confidence, first_seen, last_seen, valid_from, valid_to, evidence_ids, metadata
		 FROM edges WHERE tenant_id = $1 AND from_kind = $2 AND from_value = $3
		 ORDER BY last_seen DESC LIMIT $4 OFFSET $5`,
		tenantID, kind, value, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("repository: list edges from entity: %w", err)
	}
	defer rows.Close()

	return scanEdges(rows)
}

// ListToEntity returns a paginated list of edges targeting the specified entity.
func (r *EdgeRepo) ListToEntity(ctx context.Context, tenantID, kind, value string, limit, offset int) ([]*Edge, error) {
	if limit <= 0 || limit > 100 {
		limit = 100
	}
	rows, err := r.pool.Query(ctx,
		`SELECT id, tenant_id, from_kind, from_value, to_kind, to_value, type,
		    confidence, first_seen, last_seen, valid_from, valid_to, evidence_ids, metadata
		 FROM edges WHERE tenant_id = $1 AND to_kind = $2 AND to_value = $3
		 ORDER BY last_seen DESC LIMIT $4 OFFSET $5`,
		tenantID, kind, value, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("repository: list edges to entity: %w", err)
	}
	defer rows.Close()

	return scanEdges(rows)
}

func scanEdges(rows pgx.Rows) ([]*Edge, error) {
	var edges []*Edge
	for rows.Next() {
		e := &Edge{}
		var validTo sql.NullTime
		if err := rows.Scan(&e.ID, &e.TenantID, &e.FromKind, &e.FromValue, &e.ToKind, &e.ToValue, &e.Type,
			&e.Confidence, &e.FirstSeen, &e.LastSeen, &e.ValidFrom, &validTo, &e.EvidenceIDs, &e.Metadata); err != nil {
			return nil, fmt.Errorf("repository: scan edge: %w", err)
		}
		if validTo.Valid {
			e.ValidTo = &validTo.Time
		}
		edges = append(edges, e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("repository: iterate edges: %w", err)
	}
	return edges, nil
}
