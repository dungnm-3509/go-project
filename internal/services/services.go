package services

import (
	"context"
	"employee-mgmt/internal/models"
	"employee-mgmt/internal/repositories"
	"errors"
	"fmt"
)

var (
	ErrInvalidData = errors.New("invalid request data")
)

type EmployeeService struct {
	repo     repositories.EmployeeRepository
	deptRepo repositories.DepartmentRepository
}

func NewEmployeeService(repo repositories.EmployeeRepository, deptRepo repositories.DepartmentRepository) *EmployeeService {
	return &EmployeeService{repo: repo, deptRepo: deptRepo}
}

func (s *EmployeeService) Create(ctx context.Context, emp *models.Employee) (*models.Employee, error) {
	if emp.Name == "" || emp.Age <= 0 || emp.Salary <= 0 {
		return nil, fmt.Errorf("%w: name is required, age and salary must be > 0", ErrInvalidData)
	}

	// Verify department exists
	if emp.DepartmentID != 0 {
		_, err := s.deptRepo.GetDeptByID(ctx, emp.DepartmentID)
		if err != nil {
			return nil, fmt.Errorf("invalid departmentId: %v", err)
		}
	}

	if err := s.repo.Create(ctx, emp); err != nil {
		return nil, err
	}
	return emp, nil
}

func (s *EmployeeService) GetAll(ctx context.Context, limit, offset int, deptID int) ([]models.Employee, int, error) {
	if limit <= 0 {
		limit = 10
	}
	if offset < 0 {
		offset = 0
	}
	return s.repo.GetAll(ctx, limit, offset, deptID)
}

func (s *EmployeeService) GetByID(ctx context.Context, id int) (*models.Employee, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *EmployeeService) Update(ctx context.Context, id int, updates map[string]interface{}) (*models.Employee, error) {
	emp, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Partial update logic
	if name, ok := updates["name"].(string); ok {
		emp.Name = name
	}
	if age, ok := updates["age"].(float64); ok {
		if age <= 0 {
			return nil, fmt.Errorf("%w: age must be > 0", ErrInvalidData)
		}
		emp.Age = int(age)
	}
	if pos, ok := updates["position"].(string); ok {
		emp.Position = pos
	}
	if salary, ok := updates["salary"].(float64); ok {
		if salary <= 0 {
			return nil, fmt.Errorf("%w: salary must be > 0", ErrInvalidData)
		}
		emp.Salary = salary
	}
	if deptID, ok := updates["departmentId"].(float64); ok {
		dID := int(deptID)
		_, err := s.deptRepo.GetDeptByID(ctx, dID)
		if err != nil {
			return nil, fmt.Errorf("invalid departmentId: %v", err)
		}
		emp.DepartmentID = dID
	}

	if err := s.repo.Update(ctx, emp); err != nil {
		return nil, err
	}
	return emp, nil
}

func (s *EmployeeService) Delete(ctx context.Context, id int) error {
	return s.repo.Delete(ctx, id, false) // Default to soft delete
}

func (s *EmployeeService) Search(ctx context.Context, keyword string) ([]models.Employee, error) {
	return s.repo.Search(ctx, keyword)
}

// Department Service

type DepartmentService struct {
	repo repositories.DepartmentRepository
}

func NewDepartmentService(repo repositories.DepartmentRepository) *DepartmentService {
	return &DepartmentService{repo: repo}
}

func (s *DepartmentService) Create(ctx context.Context, dept *models.Department) (*models.Department, error) {
	if dept.Name == "" {
		return nil, fmt.Errorf("%w: name is required", ErrInvalidData)
	}
	if err := s.repo.CreateDept(ctx, dept); err != nil {
		return nil, err
	}
	return dept, nil
}

func (s *DepartmentService) GetAll(ctx context.Context) ([]models.Department, error) {
	return s.repo.GetAllDepts(ctx)
}

func (s *DepartmentService) GetEmployees(ctx context.Context, deptID int) ([]models.Employee, error) {
	// Verify dept exists
	_, err := s.repo.GetDeptByID(ctx, deptID)
	if err != nil {
		return nil, err
	}
	return s.repo.GetDeptEmployees(ctx, deptID)
}
