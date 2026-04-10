package postgres

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type Repository struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) Create(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	var recurrenceType string
	var recurrenceInterval int
	var recurrenceDaysOfMonth []int
	var recurrenceSpecificDates []string
	var recurrenceDayParity string
	var recurrenceStartDate, recurrenceEndDate interface{}
	var recurringTemplateID interface{}

	if task.Recurrence != nil {
		recurrenceType = string(task.Recurrence.Type)
		recurrenceInterval = task.Recurrence.Interval
		recurrenceDaysOfMonth = task.Recurrence.DaysOfMonth
		recurrenceSpecificDates = task.Recurrence.SpecificDates
		recurrenceDayParity = string(task.Recurrence.DayParity)
		if task.Recurrence.StartDate != "" {
			recurrenceStartDate = task.Recurrence.StartDate
		}
		if task.Recurrence.EndDate != "" {
			recurrenceEndDate = task.Recurrence.EndDate
		}
	}
	if task.RecurringTemplateID != nil {
		recurringTemplateID = *task.RecurringTemplateID
	}

	const query = `
		INSERT INTO tasks (title, description, status, created_at, updated_at, 
			recurrence_type, recurrence_interval, recurrence_days_of_month, 
			recurrence_specific_dates, recurrence_day_parity, 
			recurrence_start_date, recurrence_end_date, recurring_template_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		RETURNING id, title, description, status, created_at, updated_at, 
			recurrence_type, recurrence_interval, recurrence_days_of_month, 
			recurrence_specific_dates, recurrence_day_parity, 
			recurrence_start_date, recurrence_end_date, recurring_template_id
	`

	row := r.pool.QueryRow(ctx, query, 
		task.Title, task.Description, task.Status, task.CreatedAt, task.UpdatedAt,
		recurrenceType, recurrenceInterval, recurrenceDaysOfMonth,
		recurrenceSpecificDates, recurrenceDayParity,
		recurrenceStartDate, recurrenceEndDate, recurringTemplateID,
	)
	created, err := scanTask(row)
	if err != nil {
		return nil, err
	}

	return created, nil
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	const query = `
		SELECT id, title, description, status, created_at, updated_at, 
			recurrence_type, recurrence_interval, recurrence_days_of_month, 
			recurrence_specific_dates, recurrence_day_parity, 
			recurrence_start_date, recurrence_end_date, recurring_template_id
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
	var recurrenceType string
	var recurrenceInterval int
	var recurrenceDaysOfMonth []int
	var recurrenceSpecificDates []string
	var recurrenceDayParity string
	var recurrenceStartDate, recurrenceEndDate interface{}
	var recurringTemplateID interface{}

	if task.Recurrence != nil {
		recurrenceType = string(task.Recurrence.Type)
		recurrenceInterval = task.Recurrence.Interval
		recurrenceDaysOfMonth = task.Recurrence.DaysOfMonth
		recurrenceSpecificDates = task.Recurrence.SpecificDates
		recurrenceDayParity = string(task.Recurrence.DayParity)
		if task.Recurrence.StartDate != "" {
			recurrenceStartDate = task.Recurrence.StartDate
		}
		if task.Recurrence.EndDate != "" {
			recurrenceEndDate = task.Recurrence.EndDate
		}
	}
	if task.RecurringTemplateID != nil {
		recurringTemplateID = *task.RecurringTemplateID
	}

	const query = `
		UPDATE tasks
		SET title = $1,
			description = $2,
			status = $3,
			updated_at = $4,
			recurrence_type = $5,
			recurrence_interval = $6,
			recurrence_days_of_month = $7,
			recurrence_specific_dates = $8,
			recurrence_day_parity = $9,
			recurrence_start_date = $10,
			recurrence_end_date = $11,
			recurring_template_id = $12
		WHERE id = $13
		RETURNING id, title, description, status, created_at, updated_at, 
			recurrence_type, recurrence_interval, recurrence_days_of_month, 
			recurrence_specific_dates, recurrence_day_parity, 
			recurrence_start_date, recurrence_end_date, recurring_template_id
	`

	row := r.pool.QueryRow(ctx, query, 
		task.Title, task.Description, task.Status, task.UpdatedAt,
		recurrenceType, recurrenceInterval, recurrenceDaysOfMonth,
		recurrenceSpecificDates, recurrenceDayParity,
		recurrenceStartDate, recurrenceEndDate, recurringTemplateID,
		task.ID,
	)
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
		SELECT id, title, description, status, created_at, updated_at, 
			recurrence_type, recurrence_interval, recurrence_days_of_month, 
			recurrence_specific_dates, recurrence_day_parity, 
			recurrence_start_date, recurrence_end_date, recurring_template_id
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

type taskScanner interface {
	Scan(dest ...any) error
}

func scanTask(scanner taskScanner) (*taskdomain.Task, error) {
	var (
		task              taskdomain.Task
		status            string
		recurrenceType    string
		recurrenceInterval int
		recurrenceDaysOfMonth []byte
		recurrenceSpecificDates []byte
		recurrenceDayParity string
		startDate, endDate pgtype.Date
		recurringTemplateID *int64
	)

	if err := scanner.Scan(
		&task.ID,
		&task.Title,
		&task.Description,
		&status,
		&task.CreatedAt,
		&task.UpdatedAt,
		&recurrenceType,
		&recurrenceInterval,
		&recurrenceDaysOfMonth,
		&recurrenceSpecificDates,
		&recurrenceDayParity,
		&startDate,
		&endDate,
		&recurringTemplateID,
	); err != nil {
		return nil, err
	}

	task.Status = taskdomain.Status(status)
	
	if recurrenceType != "" {
		task.Recurrence = &taskdomain.RecurrenceSettings{
			Type:      taskdomain.RecurrenceType(recurrenceType),
			Interval:  recurrenceInterval,
			DayParity: taskdomain.DayParity(recurrenceDayParity),
		}
		
		if len(recurrenceDaysOfMonth) > 0 {
			var days []int
			if err := json.Unmarshal(recurrenceDaysOfMonth, &days); err == nil {
				task.Recurrence.DaysOfMonth = days
			}
		}
		
		if len(recurrenceSpecificDates) > 0 {
			var dates []string
			if err := json.Unmarshal(recurrenceSpecificDates, &dates); err == nil {
				task.Recurrence.SpecificDates = dates
			}
		}
		
		if startDate.Valid {
			task.Recurrence.StartDate = startDate.Time.Format("2006-01-02")
		}
		if endDate.Valid {
			task.Recurrence.EndDate = endDate.Time.Format("2006-01-02")
		}
	}
	
	if recurringTemplateID != nil {
		task.RecurringTemplateID = recurringTemplateID
	}

	return &task, nil
}
