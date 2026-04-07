package store

import (
	"task-api/models"
	"testing"
)

func newTestStore() *Store {
	return NewStore()
}

func addTask(s *Store, title string, status models.Status, userID string) (models.Task, error) {
	return s.CreateTask(models.Task{
		Title:  title,
		Status: status,
		UserId: userID,
	})
}

// T is a structure
func TestCreateTask(t *testing.T) {
	s := newTestStore()
	task, err := addTask(s, "Fix bug", models.TODO, "1")
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if task.ID == "" {
		t.Error("expected task to have an ID")
	}
	if task.Title != "Fix bug" {
		t.Errorf("expected title 'Fix bug', got '%s'", task.Title)
	}
}

func TestCreateTask_InProgressLimit(t *testing.T) {
	s := newTestStore()

	// add 3 IN_PROGRESS — will gnnna okay
	for i := 0; i < 3; i++ {
		_, err := addTask(s, "Task", models.IN_PROGRESS, "1")
		if err != nil {
			t.Fatalf("expected task %d to be created, got error: %v", i+1, err)
		}
	}

	// 4th IN_PROGRESS  need to fail
	_, err := addTask(s, "Task 4", models.IN_PROGRESS, "1")
	if err == nil {
		t.Error("expected error for 4th IN_PROGRESS task, got nil")
	}
}

func TestGetTask_NotFound(t *testing.T) {
	s := newTestStore()
	_, err := s.GetTask("fake-id-123")
	if err == nil {
		t.Error("expected error for non-existent task, got nil")
	}
}
// update task to IN_PROGRESS when user already has 3 expect error
func TestUpdateTask_StatusChange(t *testing.T) {
	s := newTestStore()

	// fill up 3 IN_PROGRESS slots
	for i := 0; i < 3; i++ {
		addTask(s, "Task", models.IN_PROGRESS, "1")
	}
	// create a TODO task
	todo, _ := addTask(s, "Todo task", models.TODO, "1")

	// try to move it to IN_PROGRESS need to  fail
	_, err := s.UpdateTask(todo.ID, models.Task{
		Title:  todo.Title,
		Status: models.IN_PROGRESS,
	})
	if err == nil {
		t.Error("expected error when updating to IN_PROGRESS at limit, got nil")
	}
}

func TestDeleteTask(t *testing.T) {
	s := newTestStore()

	task, _ := addTask(s, "To delete", models.TODO, "1")

	err := s.DeleteTask(task.ID)
	if err != nil {
		t.Fatalf("expected no error on delete, got: %v", err)
	}

	// verify it's gone
	_, err = s.GetTask(task.ID)
	if err == nil {
		t.Error("expected task to be deleted, but it still exists")
	}
}

// filter tasks by status
func TestGetAllTasks_Filter(t *testing.T) {
	s := newTestStore()

	addTask(s, "Task 1", models.TODO, "1")
	addTask(s, "Task 2", models.TODO, "1")
	addTask(s, "Task 3", models.IN_PROGRESS, "1")

	filter := TaskFilter{Status: "TODO"}
	tasks := s.GetAllTasks("1", filter)

	if len(tasks) != 2 {
		t.Errorf("expected 2 TODO tasks, got %d", len(tasks))
	}
	for _, t2 := range tasks {
		if t2.Status != models.TODO {
			t.Errorf("expected all tasks to be TODO, got %s", t2.Status)
		}
	}
}

// pagination — add 5 tasks, request page 1 limit 2 expecting 2 to  back
func TestGetAllTasks_Pagination(t *testing.T) {
	s := newTestStore()

	for i := 0; i < 5; i++ {
		addTask(s, "Task", models.TODO, "1")
	}

	filter := TaskFilter{Page: 1, Limit: 2}
	tasks := s.GetAllTasks("1", filter)

	if len(tasks) != 2 {
		t.Errorf("expected 2 tasks for page 1 limit 2, got %d", len(tasks))
	}
}
