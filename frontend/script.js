const API_URL = "http://localhost:8080/api/employees";

let employees = [];
let editingId = null;


// Show form
function showForm() {
    document.getElementById("employeeForm").style.display = "block";
}


// Hide form
function hideForm() {
    document.getElementById("employeeForm").style.display = "none";
    document.getElementById("form").reset();

    editingId = null;
    document.getElementById("employeeId").readOnly = false;
}


// Get employees from database
async function loadEmployees() {
    try {
        const response = await fetch(API_URL);

        if (!response.ok) {
            throw new Error("Unable to load employees");
        }

        employees = await response.json();

        if (!Array.isArray(employees)) {
            employees = [];
        }

        displayEmployees();

    } catch (error) {
        alert("Error loading employees: " + error.message);
    }
}


// Add or Update employee
document.getElementById("form").addEventListener("submit", async function(e) {

    e.preventDefault();

    let employee = {
        employee_id: Number(document.getElementById("employeeId").value),
        full_name: document.getElementById("fullName").value,
        email: document.getElementById("email").value,
        phone: document.getElementById("phone").value,
        department: document.getElementById("department").value,
        designation: document.getElementById("designation").value,
        joining_date: document.getElementById("joiningDate").value,
        salary: Number(document.getElementById("salary").value)
    };

    // Validate email
    let emailPattern = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;

    if (!emailPattern.test(employee.email)) {
        alert("Enter a valid email address");
        return;
    }

    // Validate phone
    let phonePattern = /^[0-9]{10}$/;

    if (!phonePattern.test(employee.phone)) {
        alert("Enter a valid 10 digit phone number");
        return;
    }

    if (employee.salary < 0) {
        alert("Salary cannot be negative");
        return;
    }

    let url = API_URL;
    let method = "POST";

    if (editingId !== null) {
        url = API_URL + "/" + editingId;
        method = "PUT";
    }

    try {
        const response = await fetch(url, {
            method: method,

            headers: {
                "Content-Type": "application/json"
            },

            body: JSON.stringify(employee)
        });

        if (response.ok) {

            alert("Employee saved successfully!");

            hideForm();

            loadEmployees();

        } else {

            let error = await response.text();

            alert("Error saving employee: " + error);
        }

    } catch (error) {
        alert("Backend connection error: " + error.message);
    }

});


// Display employees
function displayEmployees() {

    let table = document.getElementById("employeeTable");

    table.innerHTML = "";

    let search = document.getElementById("search").value.toLowerCase();

    let department = document.getElementById("departmentFilter").value;

    employees.forEach(function(emp) {

        if (
            !emp.full_name.toLowerCase().includes(search) &&
            !String(emp.employee_id).includes(search)
        ) {
            return;
        }

        if (department !== "" && emp.department !== department) {
            return;
        }

        let row = table.insertRow();

        row.insertCell(0).innerText = emp.employee_id;
        row.insertCell(1).innerText = emp.full_name;
        row.insertCell(2).innerText = emp.email;
        row.insertCell(3).innerText = emp.department;
        row.insertCell(4).innerText = emp.designation;
        row.insertCell(5).innerText = emp.salary;

        let action = row.insertCell(6);

        // View button
        let viewButton = document.createElement("button");

        viewButton.innerText = "View";

        viewButton.onclick = function() {
            viewEmployee(emp);
        };

        // Edit button
        let editButton = document.createElement("button");

        editButton.innerText = "Edit";

        editButton.onclick = function() {
            editEmployee(emp);
        };

        // Delete button
        let deleteButton = document.createElement("button");

        deleteButton.innerText = "Delete";

        deleteButton.onclick = function() {
            deleteEmployee(emp.employee_id);
        };

        action.appendChild(viewButton);
        action.appendChild(editButton);
        action.appendChild(deleteButton);

    });

}


// View employee
function viewEmployee(emp) {

    alert(
        "Employee ID: " + emp.employee_id +
        "\nName: " + emp.full_name +
        "\nEmail: " + emp.email +
        "\nPhone: " + emp.phone +
        "\nDepartment: " + emp.department +
        "\nDesignation: " + emp.designation +
        "\nJoining Date: " + emp.joining_date +
        "\nSalary: " + emp.salary
    );

}


// Edit employee
function editEmployee(emp) {

    showForm();

    document.getElementById("employeeId").value = emp.employee_id;

    document.getElementById("employeeId").readOnly = true;

    document.getElementById("fullName").value = emp.full_name;

    document.getElementById("email").value = emp.email;

    document.getElementById("phone").value = emp.phone;

    document.getElementById("department").value = emp.department;

    document.getElementById("designation").value = emp.designation;

    document.getElementById("joiningDate").value = emp.joining_date;

    document.getElementById("salary").value = emp.salary;

    editingId = emp.employee_id;

}


// Delete employee
async function deleteEmployee(id) {

    if (confirm("Are you sure you want to delete this employee?")) {

        try {

            const response = await fetch(API_URL + "/" + id, {
                method: "DELETE"
            });

            if (response.ok) {

                alert("Employee deleted successfully!");

                loadEmployees();

            } else {

                alert("Error deleting employee!");

            }

        } catch (error) {

            alert("Connection error: " + error.message);

        }

    }

}


// Search employee
document.getElementById("search").addEventListener("input", displayEmployees);


// Department filter
document.getElementById("departmentFilter").addEventListener("change", displayEmployees);


// Load employees when page opens
loadEmployees();