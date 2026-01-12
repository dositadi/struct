package main

import "fmt"

type Person struct {
	Name string
	Age  int
}

type Employee struct {
	Person
	EmployeeID string
	Department string
}

type Developer struct {
	Person
	Skills []string
	Level  string
}

func main() {
	employee := Employee{
		Person: Person{
			Name: "Ositadinma Divine .A.",
			Age:  22,
		},
		EmployeeID: "01ed23",
		Department: "Network",
	}
	fmt.Println("Employee: ", employee)

	developer := Developer{
		Person: employee.Person,
		Skills: []string{"Go", "Docker", "PostgreSQL"},
		Level:  "Junior",
	}
	fmt.Println("Developer: ", developer)

	UpdateLevel(&developer, "Senior")
	fmt.Println("Developer: ", developer)
}

func UpdateLevel(dev *Developer, newLevel string) {
	dev.Level = newLevel
}
