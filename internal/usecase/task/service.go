package task

import (
	"context"
	"fmt"
	"strings"
	"time"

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

func (s *Service) Create(ctx context.Context, input CreateInput) (*taskdomain.Task, error) {
	normalized, err := validateCreateInput(input)
	if err != nil {
		return nil, err
	}

	now := s.now()

	model := &taskdomain.Task{
		Title:       normalized.Title,
		Description: normalized.Description,
		Status:      normalized.Status,
		Recurrence:  normalized.Recurrence,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	created, err := s.repo.Create(ctx, model)
	if err != nil {
		return nil, err
	}

	if normalized.Recurrence != nil && normalized.Recurrence.Type != "" {
		s.generateRecurringTasks(ctx, created, now)
	}

	return created, nil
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
		Recurrence:  normalized.Recurrence,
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

	if input.Recurrence != nil {
		if err := validateRecurrence(input.Recurrence); err != nil {
			return UpdateInput{}, fmt.Errorf("%w: %w", ErrInvalidInput, err)
		}
	}

	return input, nil
}

func validateRecurrence(r *taskdomain.RecurrenceSettings) error {
	if r.Type == "" || r.Type == taskdomain.RecurrenceTypeNone {
		return nil
	}

	if !r.Type.Valid() {
		return fmt.Errorf("invalid recurrence type: %s", r.Type)
	}

	switch r.Type {
	case taskdomain.RecurrenceTypeDaily:
		if r.Interval < 1 {
			return fmt.Errorf("interval must be at least 1 for daily recurrence")
		}

	case taskdomain.RecurrenceTypeMonthly:
		if len(r.DaysOfMonth) == 0 {
			return fmt.Errorf("days_of_month required for monthly recurrence")
		}
		for _, day := range r.DaysOfMonth {
			if day < 1 || day > 30 {
				return fmt.Errorf("day_of_month must be between 1 and 30, got %d", day)
			}
		}

	case taskdomain.RecurrenceTypeSpecificDates:
		if len(r.SpecificDates) == 0 {
			return fmt.Errorf("specific_dates required for specific_dates recurrence")
		}
		for _, dateStr := range r.SpecificDates {
			if _, err := time.Parse("2006-01-02", dateStr); err != nil {
				return fmt.Errorf("invalid date format in specific_dates: %s (expected YYYY-MM-DD)", dateStr)
			}
		}

	case taskdomain.RecurrenceTypeEvenOddDays:
		if !r.DayParity.Valid() {
			return fmt.Errorf("day_parity must be 'even' or 'odd'")
		}
	}

	if r.StartDate != "" {
		if _, err := time.Parse("2006-01-02", r.StartDate); err != nil {
			return fmt.Errorf("invalid start_date format (expected YYYY-MM-DD)")
		}
	}

	if r.EndDate != "" {
		if _, err := time.Parse("2006-01-02", r.EndDate); err != nil {
			return fmt.Errorf("invalid end_date format (expected YYYY-MM-DD)")
		}
	}

	if r.StartDate != "" && r.EndDate != "" {
		start, _ := time.Parse("2006-01-02", r.StartDate)
		end, _ := time.Parse("2006-01-02", r.EndDate)
		if end.Before(start) {
			return fmt.Errorf("end_date must be after start_date")
		}
	}

	return nil
}

func (s *Service) generateRecurringTasks(ctx context.Context, template *taskdomain.Task, now time.Time) {
	if template.Recurrence == nil || template.Recurrence.Type == "" {
		return
	}

	dates := s.calculateRecurrenceDates(template.Recurrence, now)

	for _, date := range dates {
		scheduledAt := time.Date(date.Year(), date.Month(), date.Day(), 9, 0, 0, 0, time.UTC)

		childTask := &taskdomain.Task{
			Title:              template.Title,
			Description:        template.Description,
			Status:             taskdomain.StatusNew,
			RecurringTemplateID: &template.ID,
			CreatedAt:          now,
			UpdatedAt:          now,
		}

		_, err := s.repo.Create(ctx, childTask)
		if err != nil {
			continue
		}

		_ = scheduledAt
	}
}

func (s *Service) calculateRecurrenceDates(r *taskdomain.RecurrenceSettings, now time.Time) []time.Time {
	startDate := now
	if r.StartDate != "" {
		if parsed, err := time.Parse("2006-01-02", r.StartDate); err == nil {
			startDate = parsed
		}
	}

	endDate := now.AddDate(0, 3, 0)
	if r.EndDate != "" {
		if parsed, err := time.Parse("2006-01-02", r.EndDate); err == nil {
			endDate = parsed
		}
	}

	var dates []time.Time

	switch r.Type {
	case taskdomain.RecurrenceTypeDaily:
		for d := startDate; !d.After(endDate); d = d.AddDate(0, 0, r.Interval) {
			dates = append(dates, d)
		}

	case taskdomain.RecurrenceTypeMonthly:
		current := startDate
		for !current.After(endDate) {
			for _, day := range r.DaysOfMonth {
				if day > 28 {
					day = 28
				}
				scheduled := time.Date(current.Year(), current.Month(), day, 9, 0, 0, 0, time.UTC)
				if !scheduled.Before(startDate) && !scheduled.After(endDate) {
					dates = append(dates, scheduled)
				}
			}
			current = current.AddDate(0, 1, 0)
		}

	case taskdomain.RecurrenceTypeSpecificDates:
		for _, dateStr := range r.SpecificDates {
			if parsed, err := time.Parse("2006-01-02", dateStr); err == nil {
				if !parsed.Before(startDate) && !parsed.After(endDate) {
					dates = append(dates, parsed)
				}
			}
		}

	case taskdomain.RecurrenceTypeEvenOddDays:
		current := startDate
		for !current.After(endDate) {
			day := current.Day()
			isEven := day%2 == 0
			expectedEven := r.DayParity == taskdomain.DayParityEven

			if isEven == expectedEven {
				dates = append(dates, current)
			}
			current = current.AddDate(0, 0, 1)
		}
	}

	if len(dates) > 100 {
		dates = dates[:100]
	}

	return dates
}
