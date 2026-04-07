package handlers

import (
	"encoding/json"
	"time"

	recurrencedomain "example.com/taskservice/internal/domain/recurrence"
	taskdomain "example.com/taskservice/internal/domain/task"
)

type taskMutationDTO struct {
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      taskdomain.Status `json:"status"`
}

type taskDTO struct {
	ID               int64      `json:"id"`
	Title            string     `json:"title"`
	Description      string     `json:"description"`
	Status           taskdomain.Status `json:"status"`
	ScheduledAt      *time.Time `json:"scheduled_at,omitempty"`
	RecurrenceRuleID *int64     `json:"recurrence_rule_id,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

func newTaskDTO(task *taskdomain.Task) taskDTO {
	return taskDTO{
		ID:               task.ID,
		Title:            task.Title,
		Description:      task.Description,
		Status:           task.Status,
		ScheduledAt:      task.ScheduledAt,
		RecurrenceRuleID: task.RecurrenceRuleID,
		CreatedAt:        task.CreatedAt,
		UpdatedAt:        task.UpdatedAt,
	}
}

type recurrenceRuleDTO struct {
	ID            int64           `json:"id"`
	Title         string          `json:"title"`
	Description   string          `json:"description"`
	DefaultStatus taskdomain.Status `json:"default_status"`
	Kind          string          `json:"kind"`
	Config        json.RawMessage `json:"config"`
	AnchorAt      time.Time       `json:"anchor_at"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`
}

func newRecurrenceRuleDTO(rule *recurrencedomain.Rule) recurrenceRuleDTO {
	return recurrenceRuleDTO{
		ID:            rule.ID,
		Title:         rule.Title,
		Description:   rule.Description,
		DefaultStatus: rule.DefaultStatus,
		Kind:          string(rule.Kind),
		Config:        rule.Config,
		AnchorAt:      rule.AnchorAt,
		CreatedAt:     rule.CreatedAt,
		UpdatedAt:     rule.UpdatedAt,
	}
}
