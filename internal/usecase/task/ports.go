package task

import (
	"context"
	"time"

	recurrencedomain "example.com/taskservice/internal/domain/recurrence"
	taskdomain "example.com/taskservice/internal/domain/task"
)

type Repository interface {
	Create(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error)
	GetByID(ctx context.Context, id int64) (*taskdomain.Task, error)
	Update(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context) ([]taskdomain.Task, error)

	CreateRecurrenceSeries(ctx context.Context, rule *recurrencedomain.Rule, tasks []taskdomain.Task) (*recurrencedomain.Rule, []taskdomain.Task, error)
	GetRecurrenceRuleByID(ctx context.Context, id int64) (*recurrencedomain.Rule, error)
	ListRecurrenceRules(ctx context.Context) ([]recurrencedomain.Rule, error)
	ListScheduledAtByRecurrenceRuleID(ctx context.Context, ruleID int64) ([]time.Time, error)
	InsertTasksForRecurrenceRule(ctx context.Context, ruleID int64, tasks []taskdomain.Task) ([]taskdomain.Task, error)
}

type Usecase interface {
	Create(ctx context.Context, input CreateInput) (*CreateResult, error)
	GetByID(ctx context.Context, id int64) (*taskdomain.Task, error)
	Update(ctx context.Context, id int64, input UpdateInput) (*taskdomain.Task, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context) ([]taskdomain.Task, error)

	ListRecurrenceRules(ctx context.Context) ([]recurrencedomain.Rule, error)
	MaterializeRecurrenceRule(ctx context.Context, ruleID int64, until time.Time) ([]taskdomain.Task, error)
}

type CreateInput struct {
	Title       string
	Description string
	Status      taskdomain.Status
	ScheduledAt *time.Time
	Recurrence  *RecurrenceInput
}

type UpdateInput struct {
	Title       string
	Description string
	Status      taskdomain.Status
}

type CreateResult struct {
	Single    *taskdomain.Task
	Recurring *RecurringCreateOutcome
}

type RecurringCreateOutcome struct {
	RuleID int64               `json:"recurrence_rule_id"`
	Tasks  []taskdomain.Task   `json:"tasks"`
}
