package task

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockRepository struct {
	mock.Mock
}

func (m *MockRepository) Create(ctx context.Context, task *Task) (*Task, error) {
	args := m.Called(ctx, task)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*Task), args.Error(1)
}

func (m *MockRepository) GetByID(ctx context.Context, id int64) (*Task, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*Task), args.Error(1)
}

func (m *MockRepository) Update(ctx context.Context, task *Task) (*Task, error) {
	args := m.Called(ctx, task)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*Task), args.Error(1)
}

func (m *MockRepository) Delete(ctx context.Context, id int64) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockRepository) List(ctx context.Context) ([]Task, error) {
	args := m.Called(ctx)
	return args.Get(0).([]Task), args.Error(1)
}

func TestService_Create_WithoutRecurrence(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := NewService(mockRepo)
	
	now := time.Now()
	mockRepo.On("Create", mock.Anything, mock.MatchedBy(func(t *Task) bool {
		return t.Title == "Test Task" && t.Recurrence == nil
	})).Return(&Task{
		ID:          1,
		Title:       "Test Task",
		Status:      StatusNew,
		CreatedAt:   now,
		UpdatedAt:   now,
	}, nil)

	result, err := svc.Create(context.Background(), CreateInput{
		Title:  "Test Task",
		Status: StatusNew,
	})

	assert.NoError(t, err)
	assert.Equal(t, int64(1), result.ID)
	assert.Equal(t, "Test Task", result.Title)
	mockRepo.AssertExpectations(t)
}

func TestService_Create_WithDailyRecurrence(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := NewService(mockRepo)

	now := time.Now()
	recurrence := &RecurrenceSettings{Type: RecurrenceTypeDaily, Interval: 1}
	
	mockRepo.On("Create", mock.Anything, mock.MatchedBy(func(t *Task) bool {
		return t.Title == "Daily Task" && t.Recurrence != nil && t.Recurrence.Type == RecurrenceTypeDaily
	})).Return(&Task{
		ID:          1,
		Title:       "Daily Task",
		Status:      StatusNew,
		Recurrence:  recurrence,
		CreatedAt:   now,
		UpdatedAt:   now,
	}, nil).Once()

	mockRepo.On("Create", mock.Anything, mock.AnythingOfType("*task.Task")).Return(&Task{
		ID:          2,
		Title:       "Daily Task",
		Status:      StatusNew,
		CreatedAt:   now,
		UpdatedAt:   now,
	}, nil).Maybe()

	result, err := svc.Create(context.Background(), CreateInput{
		Title:      "Daily Task",
		Recurrence: recurrence,
	})

	assert.NoError(t, err)
	assert.Equal(t, int64(1), result.ID)
	assert.NotNil(t, result.Recurrence)
	mockRepo.AssertExpectations(t)
}

func TestService_Create_ValidationError(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := NewService(mockRepo)

	_, err := svc.Create(context.Background(), CreateInput{
		Title: "",
	})

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "title is required")
}

func TestService_Create_InvalidStatus(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := NewService(mockRepo)

	_, err := svc.Create(context.Background(), CreateInput{
		Title:  "Test",
		Status: Status("invalid"),
	})

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid status")
}

func TestService_Create_InvalidRecurrenceType(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := NewService(mockRepo)

	_, err := svc.Create(context.Background(), CreateInput{
		Title: "Test",
		Recurrence: &RecurrenceSettings{
			Type: RecurrenceType("weekly"),
		},
	})

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid recurrence type")
}

func TestService_Create_DailyRecurrence_InvalidInterval(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := NewService(mockRepo)

	_, err := svc.Create(context.Background(), CreateInput{
		Title: "Test",
		Recurrence: &RecurrenceSettings{
			Type:     RecurrenceTypeDaily,
			Interval: 0,
		},
	})

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "interval must be at least 1")
}

func TestService_Create_MonthlyRecurrence_MissingDays(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := NewService(mockRepo)

	_, err := svc.Create(context.Background(), CreateInput{
		Title: "Test",
		Recurrence: &RecurrenceSettings{
			Type:        RecurrenceTypeMonthly,
			DaysOfMonth: []int{},
		},
	})

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "days_of_month required")
}

func TestService_Create_MonthlyRecurrence_InvalidDay(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := NewService(mockRepo)

	_, err := svc.Create(context.Background(), CreateInput{
		Title: "Test",
		Recurrence: &RecurrenceSettings{
			Type:        RecurrenceTypeMonthly,
			DaysOfMonth: []int{31},
		},
	})

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "day_of_month must be between 1 and 30")
}

func TestService_Create_SpecificDatesRecurrence_MissingDates(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := NewService(mockRepo)

	_, err := svc.Create(context.Background(), CreateInput{
		Title: "Test",
		Recurrence: &RecurrenceSettings{
			Type:          RecurrenceTypeSpecificDates,
			SpecificDates: []string{},
		},
	})

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "specific_dates required")
}

func TestService_Create_SpecificDatesRecurrence_InvalidDateFormat(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := NewService(mockRepo)

	_, err := svc.Create(context.Background(), CreateInput{
		Title: "Test",
		Recurrence: &RecurrenceSettings{
			Type:          RecurrenceTypeSpecificDates,
			SpecificDates: []string{"invalid-date"},
		},
	})

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid date format")
}

func TestService_Create_EvenOddDaysRecurrence_MissingParity(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := NewService(mockRepo)

	_, err := svc.Create(context.Background(), CreateInput{
		Title: "Test",
		Recurrence: &RecurrenceSettings{
			Type:     RecurrenceTypeEvenOddDays,
			DayParity: "",
		},
	})

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "day_parity must be 'even' or 'odd'")
}

func TestService_Create_InvalidDateRange(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := NewService(mockRepo)

	_, err := svc.Create(context.Background(), CreateInput{
		Title: "Test",
		Recurrence: &RecurrenceSettings{
			Type:      RecurrenceTypeDaily,
			StartDate: "2026-05-10",
			EndDate:   "2026-04-10",
		},
	})

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "end_date must be after start_date")
}

func TestService_GetByID_InvalidID(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := NewService(mockRepo)

	_, err := svc.GetByID(context.Background(), 0)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "id must be positive")
}

func TestService_Update_InvalidID(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := NewService(mockRepo)

	_, err := svc.Update(context.Background(), 0, UpdateInput{
		Title: "Test",
	})

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "id must be positive")
}

func TestService_Delete_InvalidID(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := NewService(mockRepo)

	err := svc.Delete(context.Background(), 0)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "id must be positive")
}

func TestService_List(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := NewService(mockRepo)

	mockRepo.On("List", mock.Anything).Return([]Task{
		{ID: 1, Title: "Task 1", Status: StatusNew},
		{ID: 2, Title: "Task 2", Status: StatusDone},
	}, nil)

	result, err := svc.List(context.Background())

	assert.NoError(t, err)
	assert.Len(t, result, 2)
	assert.Equal(t, "Task 1", result[0].Title)
	mockRepo.AssertExpectations(t)
}

func TestService_Update_WithRecurrence(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := NewService(mockRepo)

	now := time.Now()
	recurrence := &RecurrenceSettings{Type: RecurrenceTypeDaily, Interval: 2}

	mockRepo.On("Update", mock.Anything, mock.MatchedBy(func(t *Task) bool {
		return t.ID == 1 && t.Title == "Updated Task" && t.Recurrence != nil
	})).Return(&Task{
		ID:          1,
		Title:       "Updated Task",
		Status:      StatusInProgress,
		Recurrence:  recurrence,
		UpdatedAt:   now,
	}, nil)

	result, err := svc.Update(context.Background(), 1, UpdateInput{
		Title:      "Updated Task",
		Status:     StatusInProgress,
		Recurrence: recurrence,
	})

	assert.NoError(t, err)
	assert.Equal(t, "Updated Task", result.Title)
	assert.NotNil(t, result.Recurrence)
	mockRepo.AssertExpectations(t)
}