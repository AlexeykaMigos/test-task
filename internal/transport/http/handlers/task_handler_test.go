package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	taskdomain "example.com/taskservice/internal/domain/task"
	taskusecase "example.com/taskservice/internal/usecase/task"
	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockUsecase struct {
	mock.Mock
}

func (m *MockUsecase) Create(ctx interface{}, input taskusecase.CreateInput) (*taskdomain.Task, error) {
	args := m.Called(ctx, input)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*taskdomain.Task), args.Error(1)
}

func (m *MockUsecase) GetByID(ctx interface{}, id int64) (*taskdomain.Task, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*taskdomain.Task), args.Error(1)
}

func (m *MockUsecase) Update(ctx interface{}, id int64, input taskusecase.UpdateInput) (*taskdomain.Task, error) {
	args := m.Called(ctx, id, input)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*taskdomain.Task), args.Error(1)
}

func (m *MockUsecase) Delete(ctx interface{}, id int64) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockUsecase) List(ctx interface{}) ([]taskdomain.Task, error) {
	args := m.Called(ctx)
	return args.Get(0).([]taskdomain.Task), args.Error(1)
}

func TestTaskHandler_Create_Success(t *testing.T) {
	mockUsecase := new(MockUsecase)
	handler := NewTaskHandler(mockUsecase)

	reqBody := taskMutationDTO{
		Title:       "Test Task",
		Description: "Description",
		Status:      taskdomain.StatusNew,
	}
	body, _ := json.Marshal(reqBody)

	mockUsecase.On("Create", mock.Anything, mock.MatchedBy(func(input taskusecase.CreateInput) bool {
		return input.Title == "Test Task"
	})).Return(&taskdomain.Task{
		ID:          1,
		Title:       "Test Task",
		Description: "Description",
		Status:      taskdomain.StatusNew,
	}, nil)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/tasks", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.Create(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
	mockUsecase.AssertExpectations(t)
}

func TestTaskHandler_Create_InvalidJSON(t *testing.T) {
	mockUsecase := new(MockUsecase)
	handler := NewTaskHandler(mockUsecase)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/tasks", bytes.NewReader([]byte("invalid json")))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.Create(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestTaskHandler_Create_UsecaseError(t *testing.T) {
	mockUsecase := new(MockUsecase)
	handler := NewTaskHandler(mockUsecase)

	reqBody := taskMutationDTO{
		Title: "",
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/tasks", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.Create(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestTaskHandler_GetByID_Success(t *testing.T) {
	mockUsecase := new(MockUsecase)
	handler := NewTaskHandler(mockUsecase)

	mockUsecase.On("GetByID", mock.Anything, int64(1)).Return(&taskdomain.Task{
		ID:    1,
		Title: "Test Task",
	}, nil)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/tasks/1", nil)
	w := httptest.NewRecorder()

	router := mux.NewRouter()
	router.HandleFunc("/api/v1/tasks/{id}", handler.GetByID)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestTaskHandler_GetByID_InvalidID(t *testing.T) {
	mockUsecase := new(MockUsecase)
	handler := NewTaskHandler(mockUsecase)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/tasks/invalid", nil)
	w := httptest.NewRecorder()

	router := mux.NewRouter()
	router.HandleFunc("/api/v1/tasks/{id}", handler.GetByID)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestTaskHandler_GetByID_NotFound(t *testing.T) {
	mockUsecase := new(MockUsecase)
	handler := NewTaskHandler(mockUsecase)

	mockUsecase.On("GetByID", mock.Anything, int64(999)).Return(nil, taskdomain.ErrNotFound)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/tasks/999", nil)
	w := httptest.NewRecorder()

	router := mux.NewRouter()
	router.HandleFunc("/api/v1/tasks/{id}", handler.GetByID)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestTaskHandler_Update_Success(t *testing.T) {
	mockUsecase := new(MockUsecase)
	handler := NewTaskHandler(mockUsecase)

	reqBody := taskMutationDTO{
		Title:       "Updated Task",
		Description: "Description",
		Status:      taskdomain.StatusInProgress,
	}
	body, _ := json.Marshal(reqBody)

	mockUsecase.On("Update", mock.Anything, int64(1), mock.Anything).Return(&taskdomain.Task{
		ID:          1,
		Title:       "Updated Task",
		Status:      taskdomain.StatusInProgress,
	}, nil)

	req := httptest.NewRequest(http.MethodPut, "/api/v1/tasks/1", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router := mux.NewRouter()
	router.HandleFunc("/api/v1/tasks/{id}", handler.Update)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestTaskHandler_Delete_Success(t *testing.T) {
	mockUsecase := new(MockUsecase)
	handler := NewTaskHandler(mockUsecase)

	mockUsecase.On("Delete", mock.Anything, int64(1)).Return(nil)

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/tasks/1", nil)
	w := httptest.NewRecorder()

	router := mux.NewRouter()
	router.HandleFunc("/api/v1/tasks/{id}", handler.Delete)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
}

func TestTaskHandler_List_Success(t *testing.T) {
	mockUsecase := new(MockUsecase)
	handler := NewTaskHandler(mockUsecase)

	mockUsecase.On("List", mock.Anything).Return([]taskdomain.Task{
		{ID: 1, Title: "Task 1"},
		{ID: 2, Title: "Task 2"},
	}, nil)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/tasks", nil)
	w := httptest.NewRecorder()

	handler.List(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestTaskHandler_Create_WithRecurrence(t *testing.T) {
	mockUsecase := new(MockUsecase)
	handler := NewTaskHandler(mockUsecase)

	reqBody := taskMutationDTO{
		Title:       "Daily Task",
		Description: "Description",
		Recurrence: &taskdomain.RecurrenceSettings{
			Type:     taskdomain.RecurrenceTypeDaily,
			Interval: 2,
		},
	}
	body, _ := json.Marshal(reqBody)

	mockUsecase.On("Create", mock.Anything, mock.MatchedBy(func(input taskusecase.CreateInput) bool {
		return input.Title == "Daily Task" && input.Recurrence != nil && input.Recurrence.Type == taskdomain.RecurrenceTypeDaily
	})).Return(&taskdomain.Task{
		ID:         1,
		Title:      "Daily Task",
		Recurrence: reqBody.Recurrence,
	}, nil)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/tasks", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.Create(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
	mockUsecase.AssertExpectations(t)
}