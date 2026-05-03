package repositories

import (
	"context"
	"database/sql"
	"employee-mgmt/internal/models"
	"fmt"
	"time"

	_ "github.com/lib/pq"
)

type sqlRepository struct {
	db *sql.DB
}

func NewSQLRepository(db *sql.DB) *sqlRepository {
	return &sqlRepository{db: db}
}

// EmployeeRepository implementation

func (r *sqlRepository) Create(ctx context.Context, emp *models.Employee) error {
	query := `
		INSERT INTO employees (name, age, position, department_id, salary, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id`
	
	now := time.Now()
	err := r.db.QueryRowContext(ctx, query, 
		emp.Name, emp.Age, emp.Position, emp.DepartmentID, emp.Salary, now, now,
	).Scan(&emp.ID)
	
	if err != nil {
		return err
	}
	emp.CreatedAt = now
	emp.UpdatedAt = now
	return nil
}

func (r *sqlRepository) GetAll(ctx context.Context, limit, offset int, deptID int) ([]models.Employee, int, error) {
	var countQuery string
	var query string
	var args []interface{}
	
	countQuery = "SELECT COUNT(*) FROM employees WHERE deleted_at IS NULL"
	query = "SELECT id, name, age, position, department_id, salary, created_at, updated_at FROM employees WHERE deleted_at IS NULL"
	
	if deptID != 0 {
		countQuery += " AND department_id = $1"
		query += " AND department_id = $1"
		args = append(args, deptID)
	}
	
	var totalCount int
	err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&totalCount)
	if err != nil {
		return nil, 0, err
	}

	query += fmt.Sprintf(" LIMIT $%d OFFSET $%d", len(args)+1, len(args)+2)
	args = append(args, limit, offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var employees []models.Employee
	for rows.Next() {
		var e models.Employee
		err := rows.Scan(&e.ID, &e.Name, &e.Age, &e.Position, &e.DepartmentID, &e.Salary, &e.CreatedAt, &e.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		employees = append(employees, e)
	}

	return employees, totalCount, nil
}

func (r *sqlRepository) GetByID(ctx context.Context, id int) (*models.Employee, error) {
	query := "SELECT id, name, age, position, department_id, salary, created_at, updated_at FROM employees WHERE id = $1 AND deleted_at IS NULL"
	var e models.Employee
	err := r.db.QueryRowContext(ctx, query, id).Scan(&e.ID, &e.Name, &e.Age, &e.Position, &e.DepartmentID, &e.Salary, &e.CreatedAt, &e.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	return &e, err
}

func (r *sqlRepository) Update(ctx context.Context, emp *models.Employee) error {
	query := `
		UPDATE employees 
		SET name = $1, age = $2, position = $3, department_id = $4, salary = $5, updated_at = $6
		WHERE id = $7 AND deleted_at IS NULL`
	
	now := time.Now()
	res, err := r.db.ExecContext(ctx, query, emp.Name, emp.Age, emp.Position, emp.DepartmentID, emp.Salary, now, emp.ID)
	if err != nil {
		return err
	}
	
	count, _ := res.RowsAffected()
	if count == 0 {
		return ErrNotFound
	}
	emp.UpdatedAt = now
	return nil
}

func (r *sqlRepository) Delete(ctx context.Context, id int, hard bool) error {
	var query string
	if hard {
		query = "DELETE FROM employees WHERE id = $1"
	} else {
		query = "UPDATE employees SET deleted_at = $2 WHERE id = $1 AND deleted_at IS NULL"
	}
	
	res, err := r.db.ExecContext(ctx, query, id, time.Now())
	if err != nil {
		return err
	}
	
	count, _ := res.RowsAffected()
	if count == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *sqlRepository) Search(ctx context.Context, keyword string) ([]models.Employee, error) {
	query := `
		SELECT id, name, age, position, department_id, salary, created_at, updated_at 
		FROM employees 
		WHERE deleted_at IS NULL AND (LOWER(name) LIKE $1 OR LOWER(position) LIKE $1)`
	
	rows, err := r.db.QueryContext(ctx, query, "%"+keyword+"%")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var employees []models.Employee
	for rows.Next() {
		var e models.Employee
		err := rows.Scan(&e.ID, &e.Name, &e.Age, &e.Position, &e.DepartmentID, &e.Salary, &e.CreatedAt, &e.UpdatedAt)
		if err != nil {
			return nil, err
		}
		employees = append(employees, e)
	}
	return employees, nil
}

// DepartmentRepository implementation

func (r *sqlRepository) CreateDept(ctx context.Context, dept *models.Department) error {
	query := "INSERT INTO departments (name, created_at) VALUES ($1, $2) RETURNING id"
	now := time.Now()
	err := r.db.QueryRowContext(ctx, query, dept.Name, now).Scan(&dept.ID)
	if err != nil {
		return err
	}
	dept.CreatedAt = now
	return nil
}

func (r *sqlRepository) GetAllDepts(ctx context.Context) ([]models.Department, error) {
	query := "SELECT id, name, created_at FROM departments"
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var depts []models.Department
	for rows.Next() {
		var d models.Department
		err := rows.Scan(&d.ID, &d.Name, &d.CreatedAt)
		if err != nil {
			return nil, err
		}
		depts = append(depts, d)
	}
	return depts, nil
}

func (r *sqlRepository) GetDeptByID(ctx context.Context, id int) (*models.Department, error) {
	query := "SELECT id, name, created_at FROM departments WHERE id = $1"
	var d models.Department
	err := r.db.QueryRowContext(ctx, query, id).Scan(&d.ID, &d.Name, &d.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	return &d, err
}

func (r *sqlRepository) GetDeptEmployees(ctx context.Context, deptID int) ([]models.Employee, error) {
	query := "SELECT id, name, age, position, department_id, salary, created_at, updated_at FROM employees WHERE department_id = $1 AND deleted_at IS NULL"
	rows, err := r.db.QueryContext(ctx, query, deptID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var employees []models.Employee
	for rows.Next() {
		var e models.Employee
		err := rows.Scan(&e.ID, &e.Name, &e.Age, &e.Position, &e.DepartmentID, &e.Salary, &e.CreatedAt, &e.UpdatedAt)
		if err != nil {
			return nil, err
		}
		employees = append(employees, e)
	}
	return employees, nil
}
