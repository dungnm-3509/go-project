package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"io/ioutil"
	"os"
	"strings"
	"sync"
	"time"

	"employee-mgmt/internal/models"
)

var (
	ErrNotFound = errors.New("resource not found")
)

type fileRepository struct {
	mu           sync.RWMutex
	employeeFile string
	deptFile     string
	employees    []models.Employee
	departments  []models.Department
	nextEmpID    int
	nextDeptID   int
}

func NewFileRepository(empFile, deptFile string) (*fileRepository, error) {
	repo := &fileRepository{
		employeeFile: empFile,
		deptFile:     deptFile,
		employees:    []models.Employee{},
		departments:  []models.Department{},
		nextEmpID:    1,
		nextDeptID:   1,
	}

	if err := repo.load(); err != nil {
		return nil, err
	}

	return repo, nil
}

func (r *fileRepository) load() error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Load Departments
	if _, err := os.Stat(r.deptFile); err == nil {
		data, err := ioutil.ReadFile(r.deptFile)
		if err == nil {
			json.Unmarshal(data, &r.departments)
			for _, d := range r.departments {
				if d.ID >= r.nextDeptID {
					r.nextDeptID = d.ID + 1
				}
			}
		}
	}

	// Load Employees
	if _, err := os.Stat(r.employeeFile); err == nil {
		data, err := ioutil.ReadFile(r.employeeFile)
		if err == nil {
			json.Unmarshal(data, &r.employees)
			for _, e := range r.employees {
				if e.ID >= r.nextEmpID {
					r.nextEmpID = e.ID + 1
				}
			}
		}
	}

	return nil
}

func (r *fileRepository) save() error {
	// This should be called while holding a lock
	deptData, _ := json.MarshalIndent(r.departments, "", "  ")
	if err := ioutil.WriteFile(r.deptFile, deptData, 0644); err != nil {
		return err
	}

	empData, _ := json.MarshalIndent(r.employees, "", "  ")
	return ioutil.WriteFile(r.employeeFile, empData, 0644)
}

// EmployeeRepository implementation

func (r *fileRepository) Create(ctx context.Context, emp *models.Employee) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	emp.ID = r.nextEmpID
	r.nextEmpID++
	emp.CreatedAt = time.Now()
	emp.UpdatedAt = time.Now()

	r.employees = append(r.employees, *emp)
	return r.save()
}

func (r *fileRepository) GetAll(ctx context.Context, limit, offset int, deptID int) ([]models.Employee, int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var filtered []models.Employee
	for _, e := range r.employees {
		if e.DeletedAt != nil {
			continue
		}
		if deptID != 0 && e.DepartmentID != deptID {
			continue
		}
		filtered = append(filtered, e)
	}

	total := len(filtered)
	if offset >= total {
		return []models.Employee{}, total, nil
	}

	end := offset + limit
	if end > total {
		end = total
	}

	return filtered[offset:end], total, nil
}

func (r *fileRepository) GetByID(ctx context.Context, id int) (*models.Employee, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, e := range r.employees {
		if e.ID == id && e.DeletedAt == nil {
			return &e, nil
		}
	}
	return nil, ErrNotFound
}

func (r *fileRepository) Update(ctx context.Context, emp *models.Employee) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for i, e := range r.employees {
		if e.ID == emp.ID && e.DeletedAt == nil {
			emp.UpdatedAt = time.Now()
			emp.CreatedAt = e.CreatedAt // Keep original
			r.employees[i] = *emp
			return r.save()
		}
	}
	return ErrNotFound
}

func (r *fileRepository) Delete(ctx context.Context, id int, hard bool) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for i, e := range r.employees {
		if e.ID == id && e.DeletedAt == nil {
			if hard {
				r.employees = append(r.employees[:i], r.employees[i+1:]...)
			} else {
				now := time.Now()
				r.employees[i].DeletedAt = &now
			}
			return r.save()
		}
	}
	return ErrNotFound
}

func (r *fileRepository) Search(ctx context.Context, keyword string) ([]models.Employee, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var results []models.Employee
	kw := strings.ToLower(keyword)
	for _, e := range r.employees {
		if e.DeletedAt != nil {
			continue
		}
		if strings.Contains(strings.ToLower(e.Name), kw) || strings.Contains(strings.ToLower(e.Position), kw) {
			results = append(results, e)
		}
	}
	return results, nil
}

// DepartmentRepository implementation

func (r *fileRepository) CreateDept(ctx context.Context, dept *models.Department) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	dept.ID = r.nextDeptID
	r.nextDeptID++
	dept.CreatedAt = time.Now()

	r.departments = append(r.departments, *dept)
	return r.save()
}

func (r *fileRepository) GetAllDepts(ctx context.Context) ([]models.Department, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.departments, nil
}

func (r *fileRepository) GetDeptByID(ctx context.Context, id int) (*models.Department, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, d := range r.departments {
		if d.ID == id {
			return &d, nil
		}
	}
	return nil, ErrNotFound
}

func (r *fileRepository) GetDeptEmployees(ctx context.Context, deptID int) ([]models.Employee, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var results []models.Employee
	for _, e := range r.employees {
		if e.DeletedAt == nil && e.DepartmentID == deptID {
			results = append(results, e)
		}
	}
	return results, nil
}
