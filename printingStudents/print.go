package printingStudents
import (
	"fmt"
	"studentManagement/models"
)
func PrintStudents(students map[string]models.Student){
	if len(students)==0{
		fmt.Println("No Students Available")
		return
	}
	fmt.Println("Student  Details: ")
	for _,student:=range students{
		fmt.Printf("Name is: %s and marks are: %d \n",student.Name, student.Marks)
	}
}