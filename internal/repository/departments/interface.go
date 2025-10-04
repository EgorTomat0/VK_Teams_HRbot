package departments

import (
	"context"
)

type DepartmentsInterface interface {
	GetAllDepartments(ctx context.Context) ([]string, error)
	GetIdByName(ctx context.Context, name string) (int, error)
}
