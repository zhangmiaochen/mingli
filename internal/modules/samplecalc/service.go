// Package samplecalc persists the R0 technical calculation as an immutable,
// versioned record. It is intentionally isolated from future 命理/占星 engines.
package samplecalc

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"

	"mingli.local/platform/internal/infrastructure/database"
	"mingli.local/platform/internal/infrastructure/ids"
	"mingli.local/platform/internal/modules/audit"
	core "mingli.local/platform/pkg/core/samplecalc"
)

var ErrNotFound = errors.New("sample calculation not found")

type Service struct {
	db *sqlx.DB
}

func New(db *sqlx.DB) *Service {
	return &Service{db: db}
}

type Calculation struct {
	ID               string
	UserID           string
	Input            core.Input
	Output           core.Output
	AlgorithmVersion string
	RuleVersion      string
	CreatedAt        time.Time
}

type record struct {
	ID               string    `db:"id"`
	UserID           string    `db:"user_id"`
	InputJSON        string    `db:"input_json"`
	OutputJSON       string    `db:"output_json"`
	AlgorithmVersion string    `db:"algorithm_version"`
	RuleVersion      string    `db:"rule_version"`
	CreatedAt        time.Time `db:"created_at"`
}

type CreateMeta struct {
	RequestID string
	IP        string
	Email     string
}

func (s *Service) Create(ctx context.Context, userID string, input core.Input, meta CreateMeta) (Calculation, error) {
	normalized, err := core.Validate(input)
	if err != nil {
		return Calculation{}, err
	}
	output, err := core.Compute(normalized)
	if err != nil {
		return Calculation{}, err
	}
	inputJSON, err := json.Marshal(normalized)
	if err != nil {
		return Calculation{}, err
	}
	outputJSON, err := json.Marshal(output)
	if err != nil {
		return Calculation{}, err
	}
	createdAt := time.Now().UTC()
	id := ids.New()
	err = database.WithTx(ctx, s.db, func(tx *sqlx.Tx) error {
		insert := tx.Rebind(`INSERT INTO sample_calculations
			(id, user_id, input_json, output_json, algorithm_version, rule_version, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?)`)
		if _, err := tx.ExecContext(ctx, insert, id, userID, string(inputJSON), string(outputJSON),
			output.AlgorithmVersion, output.RuleVersion, createdAt); err != nil {
			return fmt.Errorf("insert sample calculation: %w", err)
		}
		return audit.Record(ctx, tx, audit.Entry{
			ActorUserID:  userID,
			ActorEmail:   meta.Email,
			Action:       "sample_calculation.created",
			ResourceType: "sample_calculation",
			ResourceID:   id,
			RequestID:    meta.RequestID,
			IP:           meta.IP,
			Details: map[string]any{
				"algorithmVersion": output.AlgorithmVersion,
				"ruleVersion":      output.RuleVersion,
				"result":           output.Result,
			},
		})
	})
	if err != nil {
		return Calculation{}, err
	}
	return Calculation{
		ID:               id,
		UserID:           userID,
		Input:            normalized,
		Output:           output,
		AlgorithmVersion: output.AlgorithmVersion,
		RuleVersion:      output.RuleVersion,
		CreatedAt:        createdAt,
	}, nil
}

func (s *Service) Get(ctx context.Context, userID, id string) (Calculation, error) {
	var row record
	query := s.db.Rebind(`SELECT id, user_id, input_json, output_json, algorithm_version, rule_version, created_at
		FROM sample_calculations WHERE id = ? AND user_id = ?`)
	if err := s.db.GetContext(ctx, &row, query, id, userID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Calculation{}, ErrNotFound
		}
		return Calculation{}, fmt.Errorf("load sample calculation: %w", err)
	}
	return decodeRecord(row)
}

func (s *Service) List(ctx context.Context, userID string, limit, offset int) ([]Calculation, int, error) {
	query := s.db.Rebind(`SELECT id, user_id, input_json, output_json, algorithm_version, rule_version, created_at
		FROM sample_calculations WHERE user_id = ? ORDER BY created_at DESC, id DESC LIMIT ? OFFSET ?`)
	var rows []record
	if err := s.db.SelectContext(ctx, &rows, query, userID, limit, offset); err != nil {
		return nil, 0, fmt.Errorf("list sample calculations: %w", err)
	}
	items := make([]Calculation, 0, len(rows))
	for _, row := range rows {
		item, err := decodeRecord(row)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	countQuery := s.db.Rebind(`SELECT COUNT(*) FROM sample_calculations WHERE user_id = ?`)
	var total int
	if err := s.db.GetContext(ctx, &total, countQuery, userID); err != nil {
		return nil, 0, fmt.Errorf("count sample calculations: %w", err)
	}
	return items, total, nil
}

// ExportAllForUser returns every immutable technical-sample record owned by
// userID, oldest first. It intentionally has no pagination limit because the
// account data export must be complete; R1 volumes are small and the caller
// streams the result as a single JSON download.
func (s *Service) ExportAllForUser(ctx context.Context, userID string) ([]Calculation, error) {
	query := s.db.Rebind(`SELECT id, user_id, input_json, output_json, algorithm_version, rule_version, created_at
		FROM sample_calculations WHERE user_id = ? ORDER BY created_at ASC, id ASC`)
	var rows []record
	if err := s.db.SelectContext(ctx, &rows, query, userID); err != nil {
		return nil, fmt.Errorf("list sample calculations for export: %w", err)
	}
	items := make([]Calculation, 0, len(rows))
	for _, row := range rows {
		item, err := decodeRecord(row)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func decodeRecord(row record) (Calculation, error) {
	var input core.Input
	var output core.Output
	if err := json.Unmarshal([]byte(row.InputJSON), &input); err != nil {
		return Calculation{}, fmt.Errorf("decode sample input snapshot: %w", err)
	}
	if err := json.Unmarshal([]byte(row.OutputJSON), &output); err != nil {
		return Calculation{}, fmt.Errorf("decode sample output snapshot: %w", err)
	}
	return Calculation{
		ID:               row.ID,
		UserID:           row.UserID,
		Input:            input,
		Output:           output,
		AlgorithmVersion: row.AlgorithmVersion,
		RuleVersion:      row.RuleVersion,
		CreatedAt:        row.CreatedAt,
	}, nil
}
