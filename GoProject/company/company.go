package company

import "fmt"

type Employee interface {
	GetDetails() string
}

type FullTimeEmployee struct {
	ID     uint64
	Name   string
	Salary float64
}

type Company struct {
	Employees map[uint64]Employee
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (e FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf(
		"Full-time Employee | ID: %d | Name: %s | Salary: %.2f",
		e.ID, e.Name, e.Salary,
	)
}

func (e PartTimeEmployee) GetDetails() string {
	salary := e.HourlyRate * e.HoursWorked

	return fmt.Sprintf(
		"Part-time Employee | ID: %d | Name: %s | Salary: %.2f",
		e.ID, e.Name, salary,
	)
}

func NewCompany() *Company {
	return &Company{
		Employees: make(map[uint64]Employee),
	}
}

func (c *Company) AddEmployee(id uint64, e Employee) error {
	if _, exists := c.Employees[id]; exists {
		return fmt.Errorf("Employee with ID %d already exists", id)
	}

	c.Employees[id] = e

	return nil
}

func (c *Company) ListEmployees() {
	if len(c.Employees) == 0 {
		fmt.Println("No employees found.")
		return
	}

	for _, employee := range c.Employees {
		fmt.Println(employee.GetDetails())
	}
}
