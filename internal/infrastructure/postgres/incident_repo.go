package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/maxence-charriere/status-pulse/internal/domain/entity"
)

type IncidentRepository struct {
	db DBTX
}

func NewIncidentRepository(db DBTX) *IncidentRepository {
	return &IncidentRepository{db: db}
}

func (r *IncidentRepository) Create(ctx context.Context, i *entity.Incident) error {
	i.ID = uuid.New()
	now := time.Now()
	i.CreatedAt = now
	i.UpdatedAt = now
	if i.Status == "" {
		i.Status = entity.IncidentInvestigating
	}

	_, err := r.db.Exec(ctx,
		`INSERT INTO incidents (id, title, description, status, created_by, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		i.ID, i.Title, i.Description, i.Status, i.CreatedBy, i.CreatedAt, i.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert incident: %w", err)
	}

	for _, sid := range i.ServiceIDs {
		_, err := r.db.Exec(ctx,
			`INSERT INTO incident_services (incident_id, service_id) VALUES ($1, $2)`,
			i.ID, sid,
		)
		if err != nil {
			return fmt.Errorf("insert incident service link: %w", err)
		}
	}

	return nil
}

func (r *IncidentRepository) Update(ctx context.Context, i *entity.Incident) error {
	i.UpdatedAt = time.Now()
	tag, err := r.db.Exec(ctx,
		`UPDATE incidents SET title = $1, description = $2, status = $3, updated_at = $4
		 WHERE id = $5`,
		i.Title, i.Description, i.Status, i.UpdatedAt, i.ID,
	)
	if err != nil {
		return fmt.Errorf("update incident: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("incident not found: %s", i.ID)
	}
	return nil
}

func (r *IncidentRepository) GetByID(ctx context.Context, id uuid.UUID) (*entity.Incident, error) {
	i := &entity.Incident{}
	err := r.db.QueryRow(ctx,
		`SELECT id, title, description, status, created_by, created_at, updated_at
		 FROM incidents WHERE id = $1`, id,
	).Scan(&i.ID, &i.Title, &i.Description, &i.Status, &i.CreatedBy, &i.CreatedAt, &i.UpdatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get incident by id: %w", err)
	}

	serviceIDs, err := r.loadServiceIDs(ctx, id)
	if err != nil {
		return nil, err
	}
	i.ServiceIDs = serviceIDs

	return i, nil
}

func (r *IncidentRepository) ListActive(ctx context.Context) ([]entity.Incident, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, title, description, status, created_by, created_at, updated_at
		 FROM incidents WHERE status != $1
		 ORDER BY created_at DESC`, entity.IncidentResolved,
	)
	if err != nil {
		return nil, fmt.Errorf("list active incidents: %w", err)
	}
	defer rows.Close()

	return r.scanIncidentsWithServices(ctx, rows)
}

func (r *IncidentRepository) ListByServiceID(ctx context.Context, serviceID uuid.UUID) ([]entity.Incident, error) {
	rows, err := r.db.Query(ctx,
		`SELECT i.id, i.title, i.description, i.status, i.created_by, i.created_at, i.updated_at
		 FROM incidents i
		 JOIN incident_services s ON i.id = s.incident_id
		 WHERE s.service_id = $1
		 ORDER BY i.created_at DESC`, serviceID,
	)
	if err != nil {
		return nil, fmt.Errorf("list incidents by service: %w", err)
	}
	defer rows.Close()

	return r.scanIncidentsWithServices(ctx, rows)
}

func (r *IncidentRepository) loadServiceIDs(ctx context.Context, incidentID uuid.UUID) ([]uuid.UUID, error) {
	rows, err := r.db.Query(ctx,
		`SELECT service_id FROM incident_services WHERE incident_id = $1`, incidentID,
	)
	if err != nil {
		return nil, fmt.Errorf("load incident service IDs: %w", err)
	}
	defer rows.Close()

	var ids []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan service id: %w", err)
		}
		ids = append(ids, id)
	}
	return ids, nil
}

func (r *IncidentRepository) scanIncidentsWithServices(ctx context.Context, rows pgx.Rows) ([]entity.Incident, error) {
	var incidents []entity.Incident
	for rows.Next() {
		var i entity.Incident
		if err := rows.Scan(&i.ID, &i.Title, &i.Description, &i.Status, &i.CreatedBy, &i.CreatedAt, &i.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan incident: %w", err)
		}
		serviceIDs, err := r.loadServiceIDs(ctx, i.ID)
		if err != nil {
			return nil, err
		}
		i.ServiceIDs = serviceIDs
		incidents = append(incidents, i)
	}
	return incidents, nil
}

// IncidentUpdateRepository

type IncidentUpdateRepository struct {
	db DBTX
}

func NewIncidentUpdateRepository(db DBTX) *IncidentUpdateRepository {
	return &IncidentUpdateRepository{db: db}
}

func (r *IncidentUpdateRepository) Create(ctx context.Context, u *entity.IncidentUpdate) error {
	u.ID = uuid.New()
	if u.CreatedAt.IsZero() {
		u.CreatedAt = time.Now()
	}

	_, err := r.db.Exec(ctx,
		`INSERT INTO incident_updates (id, incident_id, status, message, created_by, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		u.ID, u.IncidentID, u.Status, u.Message, u.CreatedBy, u.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert incident update: %w", err)
	}
	return nil
}

func (r *IncidentUpdateRepository) ListByIncidentID(ctx context.Context, incidentID uuid.UUID) ([]entity.IncidentUpdate, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, incident_id, status, message, created_by, created_at
		 FROM incident_updates WHERE incident_id = $1
		 ORDER BY created_at ASC`, incidentID,
	)
	if err != nil {
		return nil, fmt.Errorf("list incident updates: %w", err)
	}
	defer rows.Close()

	var updates []entity.IncidentUpdate
	for rows.Next() {
		var u entity.IncidentUpdate
		if err := rows.Scan(&u.ID, &u.IncidentID, &u.Status, &u.Message, &u.CreatedBy, &u.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan incident update: %w", err)
		}
		updates = append(updates, u)
	}
	return updates, nil
}
