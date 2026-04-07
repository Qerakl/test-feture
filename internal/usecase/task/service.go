package task

import (
	"context"
	"fmt"
	"strings"
	"time"

	recurrencedomain "example.com/taskservice/internal/domain/recurrence"
	taskdomain "example.com/taskservice/internal/domain/task"
)

type Service struct {
	repo Repository
	now  func() time.Time
}

func NewService(repo Repository) *Service {
	return &Service{
		repo: repo,
		now:  func() time.Time { return time.Now().UTC() },
	}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (*CreateResult, error) {
	normalized, err := validateCreateInput(input)
	if err != nil {
		return nil, err
	}

	now := s.now()

	if normalized.Recurrence == nil {
		model := &taskdomain.Task{
			Title:       normalized.Title,
			Description: normalized.Description,
			Status:      normalized.Status,
			ScheduledAt: normalized.ScheduledAt,
		}
		model.CreatedAt = now
		model.UpdatedAt = now

		created, err := s.repo.Create(ctx, model)
		if err != nil {
			return nil, err
		}

		return &CreateResult{Single: created}, nil
	}

	kind, config, err := recurrenceConfigFromInput(normalized.Recurrence)
	if err != nil {
		return nil, err
	}

	anchorAt := now
	if normalized.ScheduledAt != nil {
		anchorAt = normalized.ScheduledAt.UTC()
	}

	rangeEnd := anchorAt.AddDate(0, 0, defaultMaterializationDays)
	occurrences, err := occurrencesInRange(kind, config, anchorAt, rangeEnd)
	if err != nil {
		return nil, err
	}

	if len(occurrences) == 0 {
		return nil, fmt.Errorf("%w: no occurrences in default horizon; adjust anchor or recurrence", ErrInvalidInput)
	}

	rule := &recurrencedomain.Rule{
		Title:         normalized.Title,
		Description:   normalized.Description,
		DefaultStatus: normalized.Status,
		Kind:          kind,
		Config:        config,
		AnchorAt:      anchorAt,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	tasks := make([]taskdomain.Task, 0, len(occurrences))
	for _, at := range occurrences {
		ts := at
		tasks = append(tasks, taskdomain.Task{
			Title:       normalized.Title,
			Description: normalized.Description,
			Status:      normalized.Status,
			ScheduledAt: &ts,
			CreatedAt:   now,
			UpdatedAt:   now,
		})
	}

	createdRule, createdTasks, err := s.repo.CreateRecurrenceSeries(ctx, rule, tasks)
	if err != nil {
		return nil, err
	}

	return &CreateResult{
		Recurring: &RecurringCreateOutcome{
			RuleID: createdRule.ID,
			Tasks:  createdTasks,
		},
	}, nil
}

func (s *Service) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	return s.repo.GetByID(ctx, id)
}

func (s *Service) Update(ctx context.Context, id int64, input UpdateInput) (*taskdomain.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	normalized, err := validateUpdateInput(input)
	if err != nil {
		return nil, err
	}

	model := &taskdomain.Task{
		ID:          id,
		Title:       normalized.Title,
		Description: normalized.Description,
		Status:      normalized.Status,
		UpdatedAt:   s.now(),
	}

	updated, err := s.repo.Update(ctx, model)
	if err != nil {
		return nil, err
	}

	return updated, nil
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	return s.repo.Delete(ctx, id)
}

func (s *Service) List(ctx context.Context) ([]taskdomain.Task, error) {
	return s.repo.List(ctx)
}

func (s *Service) ListRecurrenceRules(ctx context.Context) ([]recurrencedomain.Rule, error) {
	return s.repo.ListRecurrenceRules(ctx)
}

func (s *Service) MaterializeRecurrenceRule(ctx context.Context, ruleID int64, until time.Time) ([]taskdomain.Task, error) {
	if ruleID <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	until = until.UTC()

	rule, err := s.repo.GetRecurrenceRuleByID(ctx, ruleID)
	if err != nil {
		return nil, err
	}

	rangeEnd := endOfUTCDay(until)
	occurrences, err := occurrencesInRange(rule.Kind, rule.Config, rule.AnchorAt, rangeEnd)
	if err != nil {
		return nil, err
	}

	existing, err := s.repo.ListScheduledAtByRecurrenceRuleID(ctx, ruleID)
	if err != nil {
		return nil, err
	}

	seen := make(map[int64]struct{}, len(existing))
	for _, t := range existing {
		seen[t.UTC().UnixNano()] = struct{}{}
	}

	now := s.now()
	toCreate := make([]taskdomain.Task, 0)
	for _, at := range occurrences {
		if _, ok := seen[at.UTC().UnixNano()]; ok {
			continue
		}

		ts := at
		toCreate = append(toCreate, taskdomain.Task{
			Title:       rule.Title,
			Description: rule.Description,
			Status:      rule.DefaultStatus,
			ScheduledAt: &ts,
			CreatedAt:   now,
			UpdatedAt:   now,
		})
	}

	if len(toCreate) == 0 {
		return []taskdomain.Task{}, nil
	}

	return s.repo.InsertTasksForRecurrenceRule(ctx, ruleID, toCreate)
}

func endOfUTCDay(t time.Time) time.Time {
	t = t.UTC()
	return time.Date(t.Year(), t.Month(), t.Day(), 23, 59, 59, 999999999, time.UTC)
}

func validateCreateInput(input CreateInput) (CreateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return CreateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if input.Status == "" {
		input.Status = taskdomain.StatusNew
	}

	if !input.Status.Valid() {
		return CreateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	return input, nil
}

func validateUpdateInput(input UpdateInput) (UpdateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return UpdateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if !input.Status.Valid() {
		return UpdateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	return input, nil
}
