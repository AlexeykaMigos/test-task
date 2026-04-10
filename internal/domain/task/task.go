package task

import "time"

type Status string

const (
	StatusNew        Status = "new"
	StatusInProgress Status = "in_progress"
	StatusDone       Status = "done"
)

type RecurrenceType string

const (
	RecurrenceTypeNone          RecurrenceType = ""
	RecurrenceTypeDaily         RecurrenceType = "daily"
	RecurrenceTypeMonthly       RecurrenceType = "monthly"
	RecurrenceTypeSpecificDates RecurrenceType = "specific_dates"
	RecurrenceTypeEvenOddDays  RecurrenceType = "even_odd_days"
)

type DayParity string

const (
	DayParityEven DayParity = "even"
	DayParityOdd  DayParity = "odd"
)

type RecurrenceSettings struct {
	Type          RecurrenceType `json:"type"`
	Interval      int            `json:"interval"`
	DaysOfMonth   []int          `json:"days_of_month"`
	SpecificDates []string       `json:"specific_dates"`
	DayParity     DayParity      `json:"day_parity"`
	StartDate     string         `json:"start_date"`
	EndDate       string         `json:"end_date"`
}

func (rt RecurrenceType) Valid() bool {
	switch rt {
	case RecurrenceTypeNone, RecurrenceTypeDaily, RecurrenceTypeMonthly, RecurrenceTypeSpecificDates, RecurrenceTypeEvenOddDays:
		return true
	default:
		return false
	}
}

func (dp DayParity) Valid() bool {
	switch dp {
	case DayParityEven, DayParityOdd, "":
		return true
	default:
		return false
	}
}

type Task struct {
	ID                    int64                `json:"id"`
	Title                 string               `json:"title"`
	Description           string               `json:"description"`
	Status                Status               `json:"status"`
	Recurrence            *RecurrenceSettings `json:"recurrence,omitempty"`
	RecurringTemplateID   *int64               `json:"recurring_template_id,omitempty"`
	CreatedAt             time.Time            `json:"created_at"`
	UpdatedAt             time.Time            `json:"updated_at"`
}

func (s Status) Valid() bool {
	switch s {
	case StatusNew, StatusInProgress, StatusDone:
		return true
	default:
		return false
	}
}
