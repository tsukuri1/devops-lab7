package implementation

import (
	"context"
	"strings"

	"github.com/go-kit/log"
	"github.com/go-kit/log/level"
	"github.com/google/uuid"

	"example.com/student-service/student"
)

type service struct {
	repository student.Repository
	logger     log.Logger
}

// NewService создаёт новый экземпляр сервиса студентов
func NewService(repo student.Repository, logger log.Logger) student.Service {
	return &service{
		repository: repo,
		logger:     logger,
	}
}

func (s *service) Create(ctx context.Context, t student.Student) (string, error) {
	logger := log.With(s.logger, "method", "Create")
	if strings.TrimSpace(t.FullName) == "" || strings.TrimSpace(t.Group) == "" {
		return "", student.ErrInvalidStudent
	}

	id := uuid.New().String()
	t.ID = id

	if err := s.repository.CreateStudent(ctx, t); err != nil {
		_ = level.Error(logger).Log("err", err)
		return "", student.ErrCmdRepository
	}
	return id, nil
}

func (s *service) GetByID(ctx context.Context, id string) (student.Student, error) {
	logger := log.With(s.logger, "method", "GetByID")

	t, err := s.repository.GetStudentByID(ctx, id)
	if err != nil {
		_ = level.Error(logger).Log("err", err)
		return t, student.ErrStudentNotFound
	}
	return t, nil
}

func (s *service) ChangeGroup(ctx context.Context, id, group string) error {
	if strings.TrimSpace(group) == "" {
		return student.ErrInvalidGroup
	}
	return s.repository.ChangeGroupStudent(ctx, id, group)
}
