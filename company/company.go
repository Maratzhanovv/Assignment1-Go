package company

import "fmt"

type Employee interface {
	GetDetails() string
}
type FullTimeEmployee struct {
	ID            uint64
	Name          string
	MonthlySalary float64
}
type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}
type Company struct {
	employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{employees: make(map[uint64]Employee)}
}
func (f FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("%d %s Salary: %.2f", f.ID, f.Name, f.MonthlySalary)
}
func (p PartTimeEmployee) GetDetails() string {
	salary := p.HourlyRate * p.HoursWorked
	return fmt.Sprintf("%d %s Salary: %.2f", p.ID, p.Name, salary)
}
func (c *Company) AddEmployee(id uint64, e Employee) error {
	if _, ok := c.employees[id]; ok {
		return fmt.Errorf("employee already exists")
	}
	c.employees[id] = e
	return nil
}
func (c *Company) ListEmployees() {
	for _, e := range c.employees {
		fmt.Println(e.GetDetails())
	}
}
func Run() {
	c := NewCompany()
	e1 := FullTimeEmployee{1, "Ali", 300000}
	e2 := PartTimeEmployee{2, "Arman", 2000, 80}
	err := c.AddEmployee(1, e1)
	if err != nil {
		fmt.Println(err)
	}
	err = c.AddEmployee(2, e2)
	if err != nil {
		fmt.Println(err)
	}
	c.ListEmployees()
}
