package implementation_test

import (
	"context"
	"errors"
	"testing"

	"example.com/student-service/implementation"
	"example.com/student-service/repository"
	"example.com/student-service/student"
	"github.com/go-kit/log"
)

func TestStudentLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := implementation.NewService(repository.NewMemoryRepository(), log.NewNopLogger())
	input := student.Student{FullName: "Oksana Silina", Group: "PI-31", Gpa: 4.5, EnrolledOn: 1725148800}
	id, err := svc.Create(ctx, input)
	if err != nil || id == "" {
		t.Fatalf("create: %q, %v", id, err)
	}
	want := input
	want.ID = id
	if got, err := svc.GetByID(ctx, id); err != nil || got != want {
		t.Fatalf("get: %+v, %v", got, err)
	}
	if err := svc.ChangeGroup(ctx, id, "PI-32"); err != nil {
		t.Fatal(err)
	}
	want.Group = "PI-32"
	if got, err := svc.GetByID(ctx, id); err != nil || got != want {
		t.Fatalf("updated: %+v, %v", got, err)
	}
	if err := svc.ChangeGroup(ctx, id, " "); !errors.Is(err, student.ErrInvalidGroup) {
		t.Fatalf("empty group: %v", err)
	}
	if err := svc.ChangeGroup(ctx, "missing", "PI-32"); !errors.Is(err, student.ErrStudentNotFound) {
		t.Fatalf("missing: %v", err)
	}
}
