package repositories

import (
	"context"
	"employee-mgmt/internal/models"
)

type EmployeeRepository interface {
	Create(ctx context.Context, emp *models.Employee) error
	GetAll(ctx context.Context, limit, offset int, deptID int) ([]models.Employee, int, error)
	GetByID(ctx context.Context, id int) (*models.Employee, error)
	Update(ctx context.Context, emp *models.Employee) error
	Delete(ctx context.Context, id int, hard bool) error
	Search(ctx context.Context, keyword string) ([]models.Employee, error)
}

type DepartmentRepository interface {
	CreateDept(ctx context.Context, dept *models.Department) error
	GetAllDepts(ctx context.Context) ([]models.Department, error)
	GetDeptByID(ctx context.Context, id int) (*models.Department, error)
	GetDeptEmployees(ctx context.Context, deptID int) ([]models.Employee, error)
}
