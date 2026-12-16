package repository

import (
	"strings"

	"autoschool/internal/apperror"
)

// mapUnique переводит «сырые» ошибки SQLite о нарушении уникальности в наши понятные ошибки.
func mapUnique(err error) error {
	if err == nil {
		return nil
	}
	msg := err.Error()
	switch {
	case strings.Contains(msg, "UNIQUE constraint failed: users.email"):
		return apperror.ErrEmailTaken
	case strings.Contains(msg, "UNIQUE constraint failed: users.employee_id"):
		return apperror.ErrAccountExists
	case strings.Contains(msg, "UNIQUE constraint failed: users.student_id"):
		return apperror.ErrAccountExists
	case strings.Contains(msg, "UNIQUE constraint failed: groups.name"):
		return apperror.ErrGroupNameTaken
	case strings.Contains(msg, "UNIQUE constraint failed: vehicles.plate"):
		return apperror.ErrPlateTaken
	case strings.Contains(msg, "UNIQUE constraint failed: contracts.number"):
		return apperror.ErrContractNumberTaken
	case strings.Contains(msg, "FOREIGN KEY constraint failed"):
		return apperror.ErrBadReference
	}
	return err
}
