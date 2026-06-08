package main

import ( "fmt"
"studentManagement/addingStudent"
"studentManagement/deletingStudent"
"studentManagement/printingStudents"
"studentManagement/updatingStudent"
"studentManagement/models"
)
func main(){
	students:=map[string]models.Student{}
	for{
		fmt.Println()
		fmt.Println("1. Add Student")
		fmt.Println("2. upadate marks")
		fmt.Println("3. Delete Student")
		fmt.Println("4. Print Students")
		fmt.Println("5. Exit")
		fmt.Println("Enter your Choice: ")
		var choice int
		fmt.Scan(&choice)
		switch choice{
		case 1:
			var student models.Student
			fmt.Println("Enter the Student name: ")
			fmt.Scan(&student.Name)
			fmt.Println("Enter the Student Marks: ")
			fmt.Scan(&student.Marks)
			addingStudent.AddStudent(students, student)
		
		case 2:
				var name string
				var marks int
				fmt.Println("Enter Student name: ")
				fmt.Scan(&name)

				fmt.Println("Enter new marks: ")
				fmt.Scan(&marks)
				updatingStudent.UpdateMarks(students,name,marks)

		case 3:
			var name string
			fmt.Println("Enter the name of the student you want to delete: ")
			fmt.Scan(&name)
			temp:=map[string]int{}
			for k,v:=range students{
				temp[k]=v.Marks
			}
			deletingStudent.DeleteStudent(temp,name)
			newStudents:=map[string]models.Student{}
			for k,v:=range students{
				if k!=name{
					newStudents[k]=v
				}
			}
			students=newStudents
		case 4:
			printingStudents.PrintStudents(students)
		case 5:
			fmt.Println("Program Ended")
			return 
		default:
			fmt.Println("Invalid Entering check once")
		}
	}
}