package handlers

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"

	"employee-mgmt/internal/models"
	"employee-mgmt/internal/repositories"
	"employee-mgmt/internal/services"
	"employee-mgmt/internal/utils"
)

type EmployeeHandler struct {
	service *services.EmployeeService
}

func NewEmployeeHandler(s *services.EmployeeService) *EmployeeHandler {
	return &EmployeeHandler{service: s}
}

func (h *EmployeeHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	if path == "/employees" || path == "/employees/" {
		switch r.Method {
		case http.MethodPost:
			h.Create(w, r)
		case http.MethodGet:
			h.GetAll(w, r)
		default:
			utils.JSONError(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
		return
	}

	if path == "/employees/search" {
		if r.Method == http.MethodGet {
			h.Search(w, r)
		} else {
			utils.JSONError(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
		return
	}

	if path == "/export" {
		if r.Method == http.MethodPost {
			h.Export(w, r)
		} else {
			utils.JSONError(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
		return
	}

	// Handle /employees/:id
	if strings.HasPrefix(path, "/employees/") {
		idStr := strings.TrimPrefix(path, "/employees/")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			utils.JSONError(w, http.StatusBadRequest, "Invalid ID format")
			return
		}

		switch r.Method {
		case http.MethodGet:
			h.GetByID(w, r, id)
		case http.MethodPut:
			h.Update(w, r, id)
		case http.MethodDelete:
			h.Delete(w, r, id)
		default:
			utils.JSONError(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
		return
	}

	utils.JSONError(w, http.StatusNotFound, "Not found")
}

func (h *EmployeeHandler) Create(w http.ResponseWriter, r *http.Request) {
	var emp models.Employee
	if err := json.NewDecoder(r.Body).Decode(&emp); err != nil {
		utils.JSONError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}

	created, err := h.service.Create(r.Context(), &emp)
	if err != nil {
		utils.JSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	utils.JSONResponse(w, http.StatusCreated, created)
}

func (h *EmployeeHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	limit, _ := strconv.Atoi(query.Get("limit"))
	offset, _ := strconv.Atoi(query.Get("offset"))
	deptID, _ := strconv.Atoi(query.Get("departmentId"))

	employees, total, err := h.service.GetAll(r.Context(), limit, offset, deptID)
	if err != nil {
		utils.JSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.JSONResponse(w, http.StatusOK, map[string]interface{}{
		"totalCount": total,
		"employees":  employees,
	})
}

func (h *EmployeeHandler) GetByID(w http.ResponseWriter, r *http.Request, id int) {
	emp, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		if err == repositories.ErrNotFound {
			utils.JSONError(w, http.StatusNotFound, "Employee not found")
		} else {
			utils.JSONError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}
	utils.JSONResponse(w, http.StatusOK, emp)
}

func (h *EmployeeHandler) Update(w http.ResponseWriter, r *http.Request, id int) {
	var updates map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
		utils.JSONError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}

	updated, err := h.service.Update(r.Context(), id, updates)
	if err != nil {
		if err == repositories.ErrNotFound {
			utils.JSONError(w, http.StatusNotFound, "Employee not found")
		} else {
			utils.JSONError(w, http.StatusBadRequest, err.Error())
		}
		return
	}
	utils.JSONResponse(w, http.StatusOK, updated)
}

func (h *EmployeeHandler) Delete(w http.ResponseWriter, r *http.Request, id int) {
	err := h.service.Delete(r.Context(), id)
	if err != nil {
		if err == repositories.ErrNotFound {
			utils.JSONError(w, http.StatusNotFound, "Employee not found")
		} else {
			utils.JSONError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *EmployeeHandler) Search(w http.ResponseWriter, r *http.Request) {
	keyword := r.URL.Query().Get("keyword")
	results, err := h.service.Search(r.Context(), keyword)
	if err != nil {
		utils.JSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	utils.JSONResponse(w, http.StatusOK, results)
}

func (h *EmployeeHandler) Export(w http.ResponseWriter, r *http.Request) {
	employees, _, err := h.service.GetAll(r.Context(), 1000000, 0, 0)
	if err != nil {
		utils.JSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		file, _ := os.Create("data/employees.json")
		defer file.Close()
		json.NewEncoder(file).Encode(employees)
	}()

	go func() {
		defer wg.Done()
		file, _ := os.Create("data/employees.csv")
		defer file.Close()
		writer := csv.NewWriter(file)
		defer writer.Flush()
		
		writer.Write([]string{"ID", "Name", "Age", "Position", "Salary"})
		for _, e := range employees {
			writer.Write([]string{
				strconv.Itoa(e.ID),
				e.Name,
				strconv.Itoa(e.Age),
				e.Position,
				fmt.Sprintf("%.2f", e.Salary),
			})
		}
	}()

	wg.Wait()
	utils.JSONResponse(w, http.StatusOK, map[string]string{"message": "Export completed"})
}

// Department Handler

type DepartmentHandler struct {
	service *services.DepartmentService
}

func NewDepartmentHandler(s *services.DepartmentService) *DepartmentHandler {
	return &DepartmentHandler{service: s}
}

func (h *DepartmentHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	if path == "/departments" || path == "/departments/" {
		switch r.Method {
		case http.MethodPost:
			h.Create(w, r)
		case http.MethodGet:
			h.GetAll(w, r)
		default:
			utils.JSONError(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
		return
	}

	if strings.HasPrefix(path, "/departments/") && strings.HasSuffix(path, "/employees") {
		idStr := strings.TrimSuffix(strings.TrimPrefix(path, "/departments/"), "/employees")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			utils.JSONError(w, http.StatusBadRequest, "Invalid ID format")
			return
		}
		if r.Method == http.MethodGet {
			h.GetEmployees(w, r, id)
		} else {
			utils.JSONError(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
		return
	}

	utils.JSONError(w, http.StatusNotFound, "Not found")
}

func (h *DepartmentHandler) Create(w http.ResponseWriter, r *http.Request) {
	var dept models.Department
	if err := json.NewDecoder(r.Body).Decode(&dept); err != nil {
		utils.JSONError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}

	created, err := h.service.Create(r.Context(), &dept)
	if err != nil {
		utils.JSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	utils.JSONResponse(w, http.StatusCreated, created)
}

func (h *DepartmentHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	depts, err := h.service.GetAll(r.Context())
	if err != nil {
		utils.JSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	utils.JSONResponse(w, http.StatusOK, depts)
}

func (h *DepartmentHandler) GetEmployees(w http.ResponseWriter, r *http.Request, id int) {
	employees, err := h.service.GetEmployees(r.Context(), id)
	if err != nil {
		if err == repositories.ErrNotFound {
			utils.JSONError(w, http.StatusNotFound, "Department not found")
		} else {
			utils.JSONError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}
	utils.JSONResponse(w, http.StatusOK, employees)
}
