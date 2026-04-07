package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	recurrencedomain "example.com/taskservice/internal/domain/recurrence"
	taskdomain "example.com/taskservice/internal/domain/task"
)

type Repository struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) Create(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	const query = `
		INSERT INTO tasks (title, description, status, scheduled_at, recurrence_rule_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, title, description, status, scheduled_at, recurrence_rule_id, created_at, updated_at
	`

	row := r.pool.QueryRow(ctx, query,
		task.Title,
		task.Description,
		task.Status,
		task.ScheduledAt,
		task.RecurrenceRuleID,
		task.CreatedAt,
		task.UpdatedAt,
	)
	created, err := scanTask(row)
	if err != nil {
		return nil, err
	}

	return created, nil
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	const query = `
		SELECT id, title, description, status, scheduled_at, recurrence_rule_id, created_at, updated_at
		FROM tasks
		WHERE id = $1
	`

	row := r.pool.QueryRow(ctx, query, id)
	found, err := scanTask(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrNotFound
		}

		return nil, err
	}

	return found, nil
}

func (r *Repository) Update(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	const query = `
		UPDATE tasks
		SET title = $1,
			description = $2,
			status = $3,
			updated_at = $4
		WHERE id = $5
		RETURNING id, title, description, status, scheduled_at, recurrence_rule_id, created_at, updated_at
	`

	row := r.pool.QueryRow(ctx, query, task.Title, task.Description, task.Status, task.UpdatedAt, task.ID)
	updated, err := scanTask(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrNotFound
		}

		return nil, err
	}

	return updated, nil
}

func (r *Repository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM tasks WHERE id = $1`

	result, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return taskdomain.ErrNotFound
	}

	return nil
}

func (r *Repository) List(ctx context.Context) ([]taskdomain.Task, error) {
	const query = `
		SELECT id, title, description, status, scheduled_at, recurrence_rule_id, created_at, updated_at
		FROM tasks
		ORDER BY id DESC
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := make([]taskdomain.Task, 0)
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, err
		}

		tasks = append(tasks, *task)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}

func (r *Repository) GetRecurrenceRuleByID(ctx context.Context, id int64) (*recurrencedomain.Rule, error) {
	const query = `
		SELECT id, title, description, default_status, kind, config, anchor_at, created_at, updated_at
		FROM recurrence_rules
		WHERE id = $1
	`

	row := r.pool.QueryRow(ctx, query, id)
	rule, err := scanRecurrenceRule(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, recurrencedomain.ErrNotFound
		}

		return nil, err
	}

	return rule, nil
}

func (r *Repository) ListRecurrenceRules(ctx context.Context) ([]recurrencedomain.Rule, error) {
	const query = `
		SELECT id, title, description, default_status, kind, config, anchor_at, created_at, updated_at
		FROM recurrence_rules
		ORDER BY id DESC
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]recurrencedomain.Rule, 0)
	for rows.Next() {
		rule, err := scanRecurrenceRule(rows)
		if err != nil {
			return nil, err
		}

		out = append(out, *rule)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return out, nil
}

func (r *Repository) ListScheduledAtByRecurrenceRuleID(ctx context.Context, ruleID int64) ([]time.Time, error) {
	const query = `
		SELECT scheduled_at
		FROM tasks
		WHERE recurrence_rule_id = $1 AND scheduled_at IS NOT NULL
	`

	rows, err := r.pool.Query(ctx, query, ruleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var times []time.Time
	for rows.Next() {
		var t time.Time
		if err := rows.Scan(&t); err != nil {
			return nil, err
		}

		times = append(times, t.UTC())
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return times, nil
}

func (r *Repository) CreateRecurrenceSeries(ctx context.Context, rule *recurrencedomain.Rule, tasks []taskdomain.Task) (*recurrencedomain.Rule, []taskdomain.Task, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	insertRule := `
		INSERT INTO recurrence_rules (title, description, default_status, kind, config, anchor_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, title, description, default_status, kind, config, anchor_at, created_at, updated_at
	`

	row := tx.QueryRow(ctx, insertRule,
		rule.Title,
		rule.Description,
		rule.DefaultStatus,
		rule.Kind,
		rule.Config,
		rule.AnchorAt,
		rule.CreatedAt,
		rule.UpdatedAt,
	)
	createdRule, err := scanRecurrenceRule(row)
	if err != nil {
		return nil, nil, err
	}

	insertTask := `
		INSERT INTO tasks (title, description, status, scheduled_at, recurrence_rule_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, title, description, status, scheduled_at, recurrence_rule_id, created_at, updated_at
	`

	createdTasks := make([]taskdomain.Task, 0, len(tasks))
	for i := range tasks {
		t := &tasks[i]
		t.RecurrenceRuleID = &createdRule.ID

		trow := tx.QueryRow(ctx, insertTask,
			t.Title,
			t.Description,
			t.Status,
			t.ScheduledAt,
			t.RecurrenceRuleID,
			t.CreatedAt,
			t.UpdatedAt,
		)
		ct, err := scanTask(trow)
		if err != nil {
			return nil, nil, err
		}

		createdTasks = append(createdTasks, *ct)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, nil, err
	}

	return createdRule, createdTasks, nil
}

func (r *Repository) InsertTasksForRecurrenceRule(ctx context.Context, ruleID int64, tasks []taskdomain.Task) ([]taskdomain.Task, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	insertTask := `
		INSERT INTO tasks (title, description, status, scheduled_at, recurrence_rule_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, title, description, status, scheduled_at, recurrence_rule_id, created_at, updated_at
	`

	out := make([]taskdomain.Task, 0, len(tasks))
	for i := range tasks {
		t := &tasks[i]
		rid := ruleID
		t.RecurrenceRuleID = &rid

		trow := tx.QueryRow(ctx, insertTask,
			t.Title,
			t.Description,
			t.Status,
			t.ScheduledAt,
			t.RecurrenceRuleID,
			t.CreatedAt,
			t.UpdatedAt,
		)
		ct, err := scanTask(trow)
		if err != nil {
			return nil, err
		}

		out = append(out, *ct)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return out, nil
}

type taskScanner interface {
	Scan(dest ...any) error
}

func scanTask(scanner taskScanner) (*taskdomain.Task, error) {
	var (
		task   taskdomain.Task
		status string
		sa     pgtype.Timestamptz
		rid    pgtype.Int8
	)

	if err := scanner.Scan(
		&task.ID,
		&task.Title,
		&task.Description,
		&status,
		&sa,
		&rid,
		&task.CreatedAt,
		&task.UpdatedAt,
	); err != nil {
		return nil, err
	}

	task.Status = taskdomain.Status(status)
	if sa.Valid {
		t := sa.Time.UTC()
		task.ScheduledAt = &t
	}
	if rid.Valid {
		v := rid.Int64
		task.RecurrenceRuleID = &v
	}

	return &task, nil
}

func scanRecurrenceRule(scanner taskScanner) (*recurrencedomain.Rule, error) {
	var (
		rule   recurrencedomain.Rule
		status string
		kind   string
	)

	if err := scanner.Scan(
		&rule.ID,
		&rule.Title,
		&rule.Description,
		&status,
		&kind,
		&rule.Config,
		&rule.AnchorAt,
		&rule.CreatedAt,
		&rule.UpdatedAt,
	); err != nil {
		return nil, err
	}

	rule.DefaultStatus = taskdomain.Status(status)
	rule.Kind = recurrencedomain.Kind(kind)

	return &rule, nil
}
