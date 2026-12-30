package main

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strconv"
	"strings"
)

// Employee structure
type Employee struct {
	EmployeeID  int     `json:"employee_id"`
	FullName    string  `json:"full_name"`
	Email       string  `json:"email"`
	Phone       string  `json:"phone"`
	Department  string  `json:"department"`
	Designation string  `json:"designation"`
	JoiningDate string  `json:"joining_date"`
	Salary      float64 `json:"salary"`
}

func ValidateEmployee(emp Employee) string {

	if strings.TrimSpace(emp.FullName) == "" {
		return "Full name is required"
	}

	emailRegex := `^[^\s@]+@[^\s@]+\.[^\s@]+$`

	if !regexp.MustCompile(emailRegex).MatchString(emp.Email) {
		return "Invalid email address"
	}

	phoneRegex := `^[0-9]{10}$`

	if !regexp.MustCompile(phoneRegex).MatchString(emp.Phone) {
		return "Phone number must contain 10 digits"
	}

	if emp.Salary < 0 {
		return "Salary cannot be negative"
	}

	if emp.Department == "" {
		return "Department is required"
	}

	if emp.Designation == "" {
		return "Designation is required"
	}

	if emp.JoiningDate == "" {
		return "Joining date is required"
	}

	return ""
}

// Get all employees
func GetEmployees(w http.ResponseWriter, r *http.Request) {

	rows, err := DB.Query(`
		SELECT employee_id, full_name, email, phone,
		department, designation,
		DATE_FORMAT(joining_date, '%Y-%m-%d'), salary
		FROM employees
	`)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	defer rows.Close()

	var employees []Employee

	for rows.Next() {

		var emp Employee

		err := rows.Scan(
			&emp.EmployeeID,
			&emp.FullName,
			&emp.Email,
			&emp.Phone,
			&emp.Department,
			&emp.Designation,
			&emp.JoiningDate,
			&emp.Salary,
		)

		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		employees = append(employees, emp)
	}

	json.NewEncoder(w).Encode(employees)
}

// Add employee
func AddEmployee(w http.ResponseWriter, r *http.Request) {

	var emp Employee

	err := json.NewDecoder(r.Body).Decode(&emp)
	validationError := ValidateEmployee(emp)

	if validationError != "" {
		http.Error(w, validationError, http.StatusBadRequest)
		return
	}

	if err != nil {
		http.Error(w, "Invalid employee data", http.StatusBadRequest)
		return
	}

	_, err = DB.Exec(`
		INSERT INTO employees
		(employee_id, full_name, email, phone,
		department, designation, joining_date, salary)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`,
		emp.EmployeeID,
		emp.FullName,
		emp.Email,
		emp.Phone,
		emp.Department,
		emp.Designation,
		emp.JoiningDate,
		emp.Salary,
	)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Employee added successfully",
	})
}

// Get single employee
func GetEmployee(w http.ResponseWriter, r *http.Request, id int) {

	var emp Employee

	err := DB.QueryRow(`
		SELECT employee_id, full_name, email, phone,
		department, designation,
		DATE_FORMAT(joining_date, '%Y-%m-%d'), salary
		FROM employees WHERE employee_id = ?
	`, id).Scan(
		&emp.EmployeeID,
		&emp.FullName,
		&emp.Email,
		&emp.Phone,
		&emp.Department,
		&emp.Designation,
		&emp.JoiningDate,
		&emp.Salary,
	)

	if err != nil {
		http.Error(w, "Employee not found", http.StatusNotFound)
		return
	}

	json.NewEncoder(w).Encode(emp)
}

// Update employee
func UpdateEmployee(w http.ResponseWriter, r *http.Request, id int) {

	var emp Employee

	err := json.NewDecoder(r.Body).Decode(&emp)
	validationError := ValidateEmployee(emp)

	if validationError != "" {
		http.Error(w, validationError, http.StatusBadRequest)
		return
	}

	if err != nil {
		http.Error(w, "Invalid employee data", http.StatusBadRequest)
		return
	}

	_, err = DB.Exec(`
		UPDATE employees SET
		full_name = ?,
		email = ?,
		phone = ?,
		department = ?,
		designation = ?,
		joining_date = ?,
		salary = ?
		WHERE employee_id = ?
	`,
		emp.FullName,
		emp.Email,
		emp.Phone,
		emp.Department,
		emp.Designation,
		emp.JoiningDate,
		emp.Salary,
		id,
	)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"message": "Employee updated successfully",
	})
}

// Delete employee
func DeleteEmployee(w http.ResponseWriter, r *http.Request, id int) {

	_, err := DB.Exec(
		"DELETE FROM employees WHERE employee_id = ?", id,
	)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"message": "Employee deleted successfully",
	})
}

// Employee API handler
func EmployeeHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	// Allow frontend requests
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/api/employees")

	if path == "" || path == "/" {

		switch r.Method {

		case http.MethodGet:
			GetEmployees(w, r)

		case http.MethodPost:
			AddEmployee(w, r)

		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}

		return
	}

	id, err := strconv.Atoi(strings.TrimPrefix(path, "/"))

	if err != nil || id <= 0 {
		http.Error(w, "Invalid employee ID", http.StatusBadRequest)
		return
	}

	switch r.Method {

	case http.MethodGet:
		GetEmployee(w, r, id)

	case http.MethodPut:
		UpdateEmployee(w, r, id)

	case http.MethodDelete:
		DeleteEmployee(w, r, id)

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}
