package repository

import (
	"context"
	"sync"

	"example.com/student-service/student"
)

type memoryRepo struct {
	mu       sync.RWMutex
	students map[string]student.Student
}

func NewMemoryRepository() student.Repository {
	return &memoryRepo{
		students: make(map[string]student.Student),
	}
}

func (r *memoryRepo) CreateStudent(ctx context.Context, t student.Student) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.students[t.ID] = t
	return nil
}

func (r *memoryRepo) GetStudentByID(ctx context.Context, id string) (student.Student, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	t, ok := r.students[id]
	if !ok {
		return student.Student{}, student.ErrStudentNotFound
	}
	return t, nil
}

func (r *memoryRepo) ChangeGroupStudent(ctx context.Context, id, group string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	t, ok := r.students[id]
	if !ok {
		return student.ErrStudentNotFound
	}
	t.Group = group
	r.students[id] = t
	return nil
}
