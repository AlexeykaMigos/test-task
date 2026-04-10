package task

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestStatus_Valid(t *testing.T) {
	tests := []struct {
		status   Status
		expected bool
	}{
		{StatusNew, true},
		{StatusInProgress, true},
		{StatusDone, true},
		{Status("invalid"), false},
		{Status(""), false},
	}

	for _, tt := range tests {
		t.Run(string(tt.status), func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.status.Valid())
		})
	}
}

func TestRecurrenceType_Valid(t *testing.T) {
	tests := []struct {
		recType  RecurrenceType
		expected bool
	}{
		{RecurrenceTypeNone, true},
		{RecurrenceTypeDaily, true},
		{RecurrenceTypeMonthly, true},
		{RecurrenceTypeSpecificDates, true},
		{RecurrenceTypeEvenOddDays, true},
		{RecurrenceType("invalid"), false},
		{RecurrenceType("weekly"), false},
	}

	for _, tt := range tests {
		t.Run(string(tt.recType), func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.recType.Valid())
		})
	}
}

func TestDayParity_Valid(t *testing.T) {
	tests := []struct {
		parity   DayParity
		expected bool
	}{
		{DayParityEven, true},
		{DayParityOdd, true},
		{DayParity(""), true},
		{DayParity("invalid"), false},
	}

	for _, tt := range tests {
		t.Run(string(tt.parity), func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.parity.Valid())
		})
	}
}

func TestRecurrenceSettings_Fields(t *testing.T) {
	r := RecurrenceSettings{
		Type:          RecurrenceTypeDaily,
		Interval:      2,
		DaysOfMonth:   []int{1, 15},
		SpecificDates: []string{"2026-05-01"},
		DayParity:     DayParityEven,
		StartDate:     "2026-04-10",
		EndDate:       "2026-05-10",
	}

	assert.Equal(t, RecurrenceTypeDaily, r.Type)
	assert.Equal(t, 2, r.Interval)
	assert.Equal(t, []int{1, 15}, r.DaysOfMonth)
	assert.Equal(t, []string{"2026-05-01"}, r.SpecificDates)
	assert.Equal(t, DayParityEven, r.DayParity)
	assert.Equal(t, "2026-04-10", r.StartDate)
	assert.Equal(t, "2026-05-10", r.EndDate)
}

func TestTask_WithRecurrence(t *testing.T) {
	templateID := int64(1)
	task := Task{
		ID:                  1,
		Title:               "Test task",
		Description:         "Test description",
		Status:              StatusNew,
		Recurrence:          &RecurrenceSettings{Type: RecurrenceTypeDaily, Interval: 1},
		RecurringTemplateID: &templateID,
	}

	assert.NotNil(t, task.Recurrence)
	assert.Equal(t, RecurrenceTypeDaily, task.Recurrence.Type)
	assert.Equal(t, &templateID, task.RecurringTemplateID)
}

func TestTask_WithoutRecurrence(t *testing.T) {
	task := Task{
		ID:          1,
		Title:       "Test task",
		Description: "Test description",
		Status:      StatusNew,
	}

	assert.Nil(t, task.Recurrence)
	assert.Nil(t, task.RecurringTemplateID)
}