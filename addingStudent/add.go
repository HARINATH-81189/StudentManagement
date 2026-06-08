package addingStudent
import (
	"fmt"
	"studentManagement/models"
)
func AddStudent(students map[string]models.Student,student models.Student){
	students[student.Name]=student
	fmt.Println("Student added ")
}