package main

import (
	"fmt"
)

type Student struct {
	name   string
	grades []int
}

func countAverage(slice []int) float32 {
	if len(slice) == 0 {
		return 0
	}
	sum := 0
	for i := 0; i < len(slice); i++ {
		sum += slice[i]
	}
	return float32(sum) / float32(len(slice))
}

func startMenu(students []Student) {
	for {
		fmt.Println("Main menu: 1 - show students; 2 - add student; 3 - add grade; 4 - find best student; 5 - delete student; 0 - exit.")
		var option int
		fmt.Scan(&option)
		if option == 0 {
			break
		} else {
			switch option {
			case 1:
				{
					showStudents(students)
				}
			case 2:
				{
					var name string
					fmt.Println("Enter new students name: ")
					fmt.Scan(&name)
					students = addStudent(students, name)
					fmt.Println("Student was added!")
				}
			case 3:
				{
					studIndex := findStudent(students)
					if studIndex != -1 {
						fmt.Println("Enter new grade:")
						var grade int
						fmt.Scan(&grade)
						students[studIndex] = addGrade(students[studIndex], grade)
					}
				}
			case 4:
				{
					bestStudIndex := findBestStudent(students)
					if bestStudIndex != -1 {
						fmt.Println(students[bestStudIndex].name, "is the best student!")
					}
				}
			case 5:
				{
					students = deleteStudent(students)
				}
			default:
				{
					fmt.Println("Invalid enter!")
				}
			}
		}
	}
}

// main operations with student
func addStudent(slice []Student, name string) []Student {
	return append(slice, Student{name, []int{}})
}

func addGrade(stud Student, newGrade int) Student {
	if newGrade > 10 || newGrade < 1 {
		fmt.Println("Invalid enter!")
		return stud
	}
	stud.grades = append(stud.grades, newGrade)
	fmt.Println("Grade was added!")
	return stud
}

func showStudents(slice []Student) {
	for i := 0; i < len(slice); i++ {
		fmt.Println("Student:", slice[i].name)
		fmt.Println("Grades:", slice[i].grades)
		fmt.Println("GPA:", countAverage(slice[i].grades))
		fmt.Println()
	}
}

func findBestStudent(slice []Student) int {
	if len(slice) == 0 {
		return -1
	}
	index := 0
	for i := 0; i < len(slice); i++ {
		if countAverage(slice[index].grades) < countAverage(slice[i].grades) {
			index = i
		}
	}
	return index
}

func findStudent(slice []Student) int {
	fmt.Println("Choose student: ")
	for i := 0; i < len(slice); i++ {
		fmt.Println(i, slice[i].name)
	}
	var index int
	fmt.Scan(&index)
	if index < 0 || index > len(slice)-1 {
		fmt.Println("Student was not found!")
		return -1
	} else {
		return index
	}
}

func deleteStudent(slice []Student) []Student {
	index := findStudent(slice)
	if index == -1 {
		return slice
	}
	length := len(slice)
	slice[index], slice[length-1] = slice[length-1], slice[index]
	slice = slice[0 : length-1]
	fmt.Println("Student was deleted!")
	return slice
}

func main() {
	students := []Student{
		{"Alice", []int{10, 10, 10}},
		{"Nicole", []int{9, 10, 8, 9}},
		{"Jason", []int{6, 8, 5, 9, 10, 4}},
	}
	startMenu(students)
}
