package student

import "errors"

var (
	ErrStudentNotFound = errors.New("student not found")
	ErrCmdRepository   = errors.New("repository operation failed")
	ErrInvalidStudent  = errors.New("invalid student")
	ErrInvalidGroup    = errors.New("group is required")
)
