package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {

	fmt.Println("Employee Management System")

	ConnectDB()

	http.HandleFunc("/api/employees", EmployeeHandler)
	http.HandleFunc("/api/employees/", EmployeeHandler)

	fmt.Println("Server running on http://localhost:8080")

	log.Fatal(http.ListenAndServe(":8080", nil))
}
