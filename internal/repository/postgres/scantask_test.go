package postgres

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	taskdomain "example.com/taskservice/internal/domain/task"
	"github.com/stretchr/testify/assert"
)

type mockScanner struct {
	rows []interface{}
	pos  int
}

func (m *mockScanner) Scan(dest ...interface{}) error {
	if m.pos >= len(m.rows) {
		return nil
	}
	
	for i, d := range dest {
		if m.pos+i < len(m.rows) {
			switch v := d.(type) {
			case *int64:
				if val, ok := m.rows[m.pos+i].(int64); ok {
					*v = val
				}
			case *string:
				if val, ok := m.rows[m.pos+i].(string); ok {
					*v = val
				}
			case *time.Time:
				if val, ok := m.rows[m.pos+i].(time.Time); ok {
					*v = val
				}
			}
		}
	}
	m.pos++
	return nil
}

func TestScanTask_BasicTask(t *testing.T) {
	now := time.Now()
	mock := &mockScanner{
		rows: []interface{}{
			int64(1),
			"Test Task",
			"Description",
			"new",
			now,
			now,
			"",
			0,
			[]byte("[]"),
			[]byte("[]"),
			"",
			pgtype.Date{},
			pgtype.Date{},
			nil,
		},
	}

	task, err := scanTask(mock)

	assert.NoError(t, err)
	assert.NotNil(t, task)
	assert.Equal(t, int64(1), task.ID)
	assert.Equal(t, "Test Task", task.Title)
	assert.Equal(t, "Description", task.Description)
	assert.Equal(t, taskdomain.StatusNew, task.Status)
	assert.Nil(t, task.Recurrence)
	assert.Nil(t, task.RecurringTemplateID)
}

func TestScanTask_WithRecurrence(t *testing.T) {
	now := time.Now()
	mock := &mockScanner{
		rows: []interface{}{
			int64(1),
			"Test Task",
			"Description",
			"new",
			now,
			now,
			"daily",
			2,
			[]byte("[1,15]"),
			[]byte("[]"),
			"even",
			pgtype.Date{Time: time.Date(2026, 4, 10, 0, 0, 0, 0, time.UTC), Valid: true},
			pgtype.Date{Time: time.Date(2026, 5, 10, 0, 0, 0, 0, time.UTC), Valid: true},
			nil,
		},
	}

	task, err := scanTask(mock)

	assert.NoError(t, err)
	assert.NotNil(t, task)
	assert.NotNil(t, task.Recurrence)
	assert.Equal(t, taskdomain.RecurrenceTypeDaily, task.Recurrence.Type)
	assert.Equal(t, 2, task.Recurrence.Interval)
	assert.Equal(t, taskdomain.DayParityEven, task.Recurrence.DayParity)
	assert.Equal(t, "2026-04-10", task.Recurrence.StartDate)
	assert.Equal(t, "2026-05-10", task.Recurrence.EndDate)
}

func TestScanTask_WithRecurringTemplateID(t *testing.T) {
	now := time.Now()
	templateID := int64(1)
	mock := &mockScanner{
		rows: []interface{}{
			int64(2),
			"Child Task",
			"Description",
			"new",
			now,
			now,
			"",
			0,
			[]byte("[]"),
			[]byte("[]"),
			"",
			pgtype.Date{},
			pgtype.Date{},
			&templateID,
		},
	}

	task, err := scanTask(mock)

	assert.NoError(t, err)
	assert.NotNil(t, task)
	assert.NotNil(t, task.RecurringTemplateID)
	assert.Equal(t, int64(1), *task.RecurringTemplateID)
}

func TestScanTask_WithSpecificDates(t *testing.T) {
	now := time.Now()
	mock := &mockScanner{
		rows: []interface{}{
			int64(1),
			"Test Task",
			"Description",
			"new",
			now,
			now,
			"specific_dates",
			0,
			[]byte("[]"),
			[]byte(`["2026-05-01","2026-06-01"]`),
			"",
			pgtype.Date{},
			pgtype.Date{},
			nil,
		},
	}

	task, err := scanTask(mock)

	assert.NoError(t, err)
	assert.NotNil(t, task)
	assert.NotNil(t, task.Recurrence)
	assert.Equal(t, taskdomain.RecurrenceTypeSpecificDates, task.Recurrence.Type)
	assert.Equal(t, []string{"2026-05-01", "2026-06-01"}, task.Recurrence.SpecificDates)
}