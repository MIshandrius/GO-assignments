package company

import "fmt"

type Employee interface{
	GetDetails() string
}

type FullTimeEmployee struct{
	ID uin64
	Name string
	Salary float64
}

type Company struct{
	Employees map[uin64]Employee
}

type PartTimeEmployee struct{
	ID uin64
	Name string
	HourlyRate float64
	HoursWorked float64
}

func (e FullTimeEmployee) GetDetails() string{
	return fmt.Sprintf(
		"Full-time Employee | ID: %d | Name: %s | Salary: %.2f",
		e.ID, e.Name, e.Salary,
	)
}

func (e PartTimeEmployee) GetDetails() string{
	salary := e.HourlyRate * e.HoursWorked

	return fmt.Sprintf(
		"Part-time Employee | ID: %d | Name: %s | Salary: %.2f",
		e.ID, e.Name, salary,
	)
}

func NewCompany() *Company{
	return &Company{
		Employees: make(map[uin64]Employee),
	}
}

func (c *Company) AddEmployee(id uin64, e Employee) error{
	if _, exists := c.Employees[id]; exists{
		return fmt.Errorf("Employee with ID %d already exists", id)
	}

	c.Employees[id] = e

	return nil
}

func (c *Company) ListEmployees(){
	for _, exists := range c.Employees{
		fmt.Println(employee.GetDetails())
	}
}