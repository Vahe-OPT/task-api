package store

import (
	"errors"
	"strings"
	"sync"
	"task-api/models"
	"time"

	"github.com/google/uuid"
)

type Store struct {
	tasks map[string]models.Task
	users map[string]models.User
	// a read and write mutex to make a astore safe for concurrent access
	// (preventing data raices for reading a nd writing in the same time)
	// read and write lock
	mu sync.RWMutex
}

type TaskFilter struct {
	Status string
	Search string
	Page   int
	Limit  int
}

func NewStore() *Store {
	s := &Store{
		tasks: make(map[string]models.Task),
		users: make(map[string]models.User),
	}
	// simple seeder
	s.users["1"] = models.User{ID: "1", Username: "john", Password: "1234"}
	return s
}

func (s *Store) CreateTask(task models.Task) (models.Task, error) {
	s.mu.Lock()
	// release the lock (cuz it is not automatically released)
	defer s.mu.Unlock()

	if task.Status == models.IN_PROGRESS && s.CountInProgress(task.UserId) >= 3 {
		return models.Task{}, errors.New("maximum 3 tasks in progress are allowed")
	}

	task.ID = uuid.New().String()
	task.CreatedAt = time.Now()
	s.tasks[task.ID] = task
	return task, nil
}

func (s *Store) GetTask(id string) (models.Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	task, exists := s.tasks[id]
	if !exists {
		return models.Task{}, errors.New("taks not found!")
	}
	return task, nil
}

// type TaskFilter struct {
//
//	      Status string
//	      Search string
//	      Page   int
//	      Limit  int
//	}
func (s *Store) GetAllTasks(userID string, filter TaskFilter) []models.Task {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []models.Task
	for _, t := range s.tasks {
		// only this users taksss
		if t.UserId != userID {
			continue
		}

		if filter.Status != "" && string(t.Status) != filter.Status {
			continue
		}
		if filter.Search != "" {
			search := strings.ToLower(filter.Search)
			if !strings.Contains(strings.ToLower(t.Title), search) && !strings.Contains(strings.ToLower(t.Description), search) {
				continue
			}
		}
		result = append(result, t)
	}
	// the pagination part
	if filter.Limit <= 0 {
		filter.Limit = 10
	}
	if filter.Page <= 0 {
		filter.Page = 1 // start from page 1 by default
	}
	//  it is like calculating from where to start slicing
	start := (filter.Page - 1) * filter.Limit
	// and if it is out of bounds [ ]
	if start >= len(result) {
		return []models.Task{}
	}
	//   calculate where to stop the slicing
	end := start + filter.Limit
	if end > len(result) {
		end = len(result)
	}
	return result[start:end]
}

func (s *Store) UpdateTask(id string, updated models.Task) (models.Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	task, exists := s.tasks[id]
	if !exists {
		return models.Task{}, errors.New("taks not found!")
	}
	if updated.Status == models.IN_PROGRESS && task.Status != models.IN_PROGRESS {
		if s.CountInProgress(task.UserId) >= 3 {
			return models.Task{}, errors.New("max 3 tasks in progress allowed")
		}
	}

	task.Title = updated.Title
	task.Description = updated.Description
	task.Status = updated.Status
	task.UpdatedAt = time.Now()
	s.tasks[id] = task

	return task, nil
}

func (s *Store) DeleteTask(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, exists := s.tasks[id]
	if !exists {
		return errors.New("task not found!")
	}
	delete(s.tasks, id)
	return nil
}

func (s *Store) CountInProgress(userID string) int {
	count := 0
	for _, t := range s.tasks {
		if t.UserId == userID && t.Status ==
			models.IN_PROGRESS {
			count++
		}
	}
	return count
}

func (s *Store) GetUserByUsername(username string) (models.User, error) {
	for _, user := range s.users {
		if user.Username == username {
			return user, nil
		}
	}
	return models.User{}, errors.New("user not founded")
}
