package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// IOCRepo implements IOCRepository backed by PostgreSQL.
type IOCRepo struct {
	pool *pgxpool.Pool
}

var _ IOCRepository = (*IOCRepo)(nil)

// Upsert inserts or updates an IOC. On conflict (tenant_id, type, value),
// it updates the scores, verdict, AI summary, and metadata.
func (r *IOCRepo) Upsert(ctx context.Context, ioc *IOC) error {
	if ioc.ID == "" {
		return errors.New("repository: IOC ID is required")
	}
	_, err := r.pool.Exec(ctx,
		`INSERT INTO ioc (id, tenant_id, type, value, raw, first_seen, last_seen,
		    current_verdict, current_threat, current_confidence, current_reputation,
		    current_evidence, ai_summary, needs_human_review, metadata, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
		 ON CONFLICT (tenant_id, type, value) DO UPDATE SET
		    last_seen = EXCLUDED.last_seen,
		    current_verdict = EXCLUDED.current_verdict,
		    current_threat = EXCLUDED.current_threat,
		    current_confidence = EXCLUDED.current_confidence,
		    current_reputation = EXCLUDED.current_reputation,
		    current_evidence = EXCLUDED.current_evidence,
		    ai_summary = EXCLUDED.ai_summary,
		    needs_human_review = EXCLUDED.needs_human_review,
		    metadata = EXCLUDED.metadata,
		    updated_at = EXCLUDED.updated_at`,
		ioc.ID, ioc.TenantID, ioc.Type, ioc.Value, ioc.Raw, ioc.FirstSeen, ioc.LastSeen,
		ioc.CurrentVerdict, ioc.CurrentThreat, ioc.CurrentConfidence, ioc.CurrentReputation,
		ioc.CurrentEvidence, ioc.AISummary, ioc.NeedsHumanReview, ioc.Metadata, ioc.UpdatedAt)
	if err != nil {
		return fmt.Errorf("repository: upsert ioc: %w", err)
	}
	return nil
}

// GetByID retrieves an IOC by its unique identifier.
func (r *IOCRepo) GetByID(ctx context.Context, id string) (*IOC, error) {
	ioc := &IOC{}
	err := r.pool.QueryRow(ctx,
		`SELECT id, tenant_id, type, value, raw, first_seen, last_seen,
		    current_verdict, current_threat, current_confidence, current_reputation,
		    current_evidence, ai_summary, needs_human_review, metadata, updated_at
		 FROM ioc WHERE id = $1`, id).
		Scan(&ioc.ID, &ioc.TenantID, &ioc.Type, &ioc.Value, &ioc.Raw, &ioc.FirstSeen, &ioc.LastSeen,
			&ioc.CurrentVerdict, &ioc.CurrentThreat, &ioc.CurrentConfidence, &ioc.CurrentReputation,
			&ioc.CurrentEvidence, &ioc.AISummary, &ioc.NeedsHumanReview, &ioc.Metadata, &ioc.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("repository: get ioc by id: %w", err)
	}
	return ioc, nil
}

// GetByTypeValue retrieves an IOC by tenant ID, type, and value.
func (r *IOCRepo) GetByTypeValue(ctx context.Context, tenantID, iocType, value string) (*IOC, error) {
	ioc := &IOC{}
	err := r.pool.QueryRow(ctx,
		`SELECT id, tenant_id, type, value, raw, first_seen, last_seen,
		    current_verdict, current_threat, current_confidence, current_reputation,
		    current_evidence, ai_summary, needs_human_review, metadata, updated_at
		 FROM ioc WHERE tenant_id = $1 AND type = $2 AND value = $3`, tenantID, iocType, value).
		Scan(&ioc.ID, &ioc.TenantID, &ioc.Type, &ioc.Value, &ioc.Raw, &ioc.FirstSeen, &ioc.LastSeen,
			&ioc.CurrentVerdict, &ioc.CurrentThreat, &ioc.CurrentConfidence, &ioc.CurrentReputation,
			&ioc.CurrentEvidence, &ioc.AISummary, &ioc.NeedsHumanReview, &ioc.Metadata, &ioc.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("repository: get ioc by type/value: %w", err)
	}
	return ioc, nil
}

// UpdateScores updates the threat, confidence, reputation, evidence scores and verdict for an IOC.
func (r *IOCRepo) UpdateScores(ctx context.Context, id string, threat, confidence, reputation, evidence int, verdict string) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE ioc SET current_threat = $2, current_confidence = $3, current_reputation = $4,
		    current_evidence = $5, current_verdict = $6, updated_at = now()
		 WHERE id = $1`,
		id, threat, confidence, reputation, evidence, verdict)
	if err != nil {
		return fmt.Errorf("repository: update ioc scores: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// ListByTenant returns a paginated list of IOCs for the given tenant.
func (r *IOCRepo) ListByTenant(ctx context.Context, tenantID string, limit, offset int) ([]*IOC, error) {
	if limit <= 0 || limit > 100 {
		limit = 100
	}
	rows, err := r.pool.Query(ctx,
		`SELECT id, tenant_id, type, value, raw, first_seen, last_seen,
		    current_verdict, current_threat, current_confidence, current_reputation,
		    current_evidence, ai_summary, needs_human_review, metadata, updated_at
		 FROM ioc WHERE tenant_id = $1
		 ORDER BY last_seen DESC LIMIT $2 OFFSET $3`,
		tenantID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("repository: list iocs: %w", err)
	}
	defer rows.Close()

	var iocs []*IOC
	for rows.Next() {
		ioc := &IOC{}
		if err := rows.Scan(&ioc.ID, &ioc.TenantID, &ioc.Type, &ioc.Value, &ioc.Raw, &ioc.FirstSeen, &ioc.LastSeen,
			&ioc.CurrentVerdict, &ioc.CurrentThreat, &ioc.CurrentConfidence, &ioc.CurrentReputation,
			&ioc.CurrentEvidence, &ioc.AISummary, &ioc.NeedsHumanReview, &ioc.Metadata, &ioc.UpdatedAt); err != nil {
			return nil, fmt.Errorf("repository: scan ioc: %w", err)
		}
		iocs = append(iocs, ioc)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("repository: iterate iocs: %w", err)
	}
	return iocs, nil
}

// ListByVerdict returns a paginated list of IOCs filtered by verdict for the given tenant.
func (r *IOCRepo) ListByVerdict(ctx context.Context, tenantID, verdict string, limit, offset int) ([]*IOC, error) {
	if limit <= 0 || limit > 100 {
		limit = 100
	}
	rows, err := r.pool.Query(ctx,
		`SELECT id, tenant_id, type, value, raw, first_seen, last_seen,
		    current_verdict, current_threat, current_confidence, current_reputation,
		    current_evidence, ai_summary, needs_human_review, metadata, updated_at
		 FROM ioc WHERE tenant_id = $1 AND current_verdict = $2
		 ORDER BY last_seen DESC LIMIT $3 OFFSET $4`,
		tenantID, verdict, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("repository: list iocs by verdict: %w", err)
	}
	defer rows.Close()

	var iocs []*IOC
	for rows.Next() {
		ioc := &IOC{}
		if err := rows.Scan(&ioc.ID, &ioc.TenantID, &ioc.Type, &ioc.Value, &ioc.Raw, &ioc.FirstSeen, &ioc.LastSeen,
			&ioc.CurrentVerdict, &ioc.CurrentThreat, &ioc.CurrentConfidence, &ioc.CurrentReputation,
			&ioc.CurrentEvidence, &ioc.AISummary, &ioc.NeedsHumanReview, &ioc.Metadata, &ioc.UpdatedAt); err != nil {
			return nil, fmt.Errorf("repository: scan ioc: %w", err)
		}
		iocs = append(iocs, ioc)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("repository: iterate iocs: %w", err)
	}
	return iocs, nil
}

// EvidenceRepo implements EvidenceRepository backed by PostgreSQL.
type EvidenceRepo struct {
	pool *pgxpool.Pool
}

var _ EvidenceRepository = (*EvidenceRepo)(nil)

// Create inserts a new evidence record into the database.
func (r *EvidenceRepo) Create(ctx context.Context, e *Evidence) error {
	if e.ID == "" {
		return errors.New("repository: evidence ID is required")
	}
	_, err := r.pool.Exec(ctx,
		`INSERT INTO evidence (id, ioc_id, tenant_id, provider, provider_version, field, value,
		    observed_at, source_confidence, raw_ref, metadata)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`,
		e.ID, e.IOCID, e.TenantID, e.Provider, e.ProviderVersion, e.Field, e.Value,
		e.ObservedAt, e.SourceConfidence, e.RawRef, e.Metadata)
	if err != nil {
		return fmt.Errorf("repository: create evidence: %w", err)
	}
	return nil
}

// GetByIOC returns a paginated list of evidence records for the specified IOC.
func (r *EvidenceRepo) GetByIOC(ctx context.Context, iocID string, limit, offset int) ([]*Evidence, error) {
	if limit <= 0 || limit > 100 {
		limit = 100
	}
	rows, err := r.pool.Query(ctx,
		`SELECT id, ioc_id, tenant_id, provider, provider_version, field, value,
		    observed_at, source_confidence, raw_ref, metadata
		 FROM evidence WHERE ioc_id = $1
		 ORDER BY observed_at DESC LIMIT $2 OFFSET $3`,
		iocID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("repository: list evidence by ioc: %w", err)
	}
	defer rows.Close()
	return scanEvidenceRows(rows)
}

// ListByTenant returns a paginated list of evidence records for the given tenant.
func (r *EvidenceRepo) ListByTenant(ctx context.Context, tenantID string, limit, offset int) ([]*Evidence, error) {
	if limit <= 0 || limit > 100 {
		limit = 100
	}
	rows, err := r.pool.Query(ctx,
		`SELECT id, ioc_id, tenant_id, provider, provider_version, field, value,
		    observed_at, source_confidence, raw_ref, metadata
		 FROM evidence WHERE tenant_id = $1
		 ORDER BY observed_at DESC LIMIT $2 OFFSET $3`,
		tenantID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("repository: list evidence by tenant: %w", err)
	}
	defer rows.Close()
	return scanEvidenceRows(rows)
}

// scanEvidenceRows iterates rows and scans each into an Evidence.
func scanEvidenceRows(rows pgx.Rows) ([]*Evidence, error) {
	var evidences []*Evidence
	for rows.Next() {
		e := &Evidence{}
		if err := rows.Scan(&e.ID, &e.IOCID, &e.TenantID, &e.Provider, &e.ProviderVersion, &e.Field, &e.Value,
			&e.ObservedAt, &e.SourceConfidence, &e.RawRef, &e.Metadata); err != nil {
			return nil, fmt.Errorf("repository: scan evidence: %w", err)
		}
		evidences = append(evidences, e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("repository: iterate evidence: %w", err)
	}
	return evidences, nil
}
