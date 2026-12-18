package company
import "fmt"
func Run() {
	c := NewCompany()
	err := c.AddEmployee(1, FullTimeEmployee{ID: 1, Name: "Aida", MonthlySalary: 2500})
	if err != nil {
		fmt.Println("Error:", err)
	}
	err = c.AddEmployee(2, PartTimeEmployee{ID: 2, Name: "Timur", HourlyRate: 12.5, HoursWorked: 80})
	if err != nil {
		fmt.Println("Error:", err)
	}
	err = c.AddEmployee(1, FullTimeEmployee{ID: 1, Name: "Duplicate", MonthlySalary: 1000})
	if err != nil {
		fmt.Println("Error:", err)
	}
	c.ListEmployees()
}