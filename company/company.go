package company

import (
	"fmt"
	"sort"
)

// Employee is anything that can describe itself (C1).
type Employee interface {
	GetDetails() string
}

// FullTimeEmployee is paid a fixed monthly salary (C2).
type FullTimeEmployee struct {
	ID            uint64
	Name          string
	MonthlySalary float64
}

// PartTimeEmployee is paid by the hour (C2).
type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

// GetDetails describes a full-time employee (C2).
func (f FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("[Full-time] ID: %d, Name: %s, Monthly salary: %.2f",
		f.ID, f.Name, f.MonthlySalary)
}

// GetDetails describes a part-time employee and their pay for the hours worked (C2).
func (p PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf("[Part-time] ID: %d, Name: %s, Rate: %.2f/h, Hours: %.1f, Pay: %.2f",
		p.ID, p.Name, p.HourlyRate, p.HoursWorked, p.HourlyRate*p.HoursWorked)
}

// Company stores employees in a map keyed by ID (C3).
type Company struct {
	employees map[uint64]Employee
}

// NewCompany returns an empty company with its map ready to use (C3).
func NewCompany() *Company {
	return &Company{employees: make(map[uint64]Employee)}
}

// AddEmployee adds e under id, or returns an error if the ID is already used (C4).
func (c *Company) AddEmployee(id uint64, e Employee) error {
	if _, exists := c.employees[id]; exists {
		return fmt.Errorf("employee with ID %d already exists", id)
	}
	c.employees[id] = e
	return nil
}

// ListEmployees prints every employee's details, sorted by ID (C5).
// Each value's own GetDetails method runs, whatever its concrete type is.
func (c *Company) ListEmployees() {
	if len(c.employees) == 0 {
		fmt.Println("No employees.")
		return
	}
	ids := make([]uint64, 0, len(c.employees))
	for id := range c.employees {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })

	for _, id := range ids {
		fmt.Println(c.employees[id].GetDetails())
	}
}

// Run fills a company with sample employees, shows a duplicate-ID error and lists everyone.
func Run() {
	c := NewCompany()

	fmt.Println()
	fmt.Println("=== Company ===")

	aliya := FullTimeEmployee{ID: 1, Name: "Aliya", MonthlySalary: 450000}
	timur := PartTimeEmployee{ID: 2, Name: "Timur", HourlyRate: 2500, HoursWorked: 60}
	dana := FullTimeEmployee{ID: 3, Name: "Dana", MonthlySalary: 520000}
	// Arman reuses ID 2, so AddEmployee refuses him.
	arman := PartTimeEmployee{ID: 2, Name: "Arman", HourlyRate: 2000, HoursWorked: 20}

	addOrReport(c, aliya.ID, aliya)
	addOrReport(c, timur.ID, timur)
	addOrReport(c, dana.ID, dana)
	addOrReport(c, arman.ID, arman)

	c.ListEmployees()
}

func addOrReport(c *Company, id uint64, e Employee) {
	if err := c.AddEmployee(id, e); err != nil {
		fmt.Println("Error:", err)
	}
}
