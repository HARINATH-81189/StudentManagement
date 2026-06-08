package updatingStudent
import ("fmt"
"studentManagement/models")
func UpdateMarks(students map[string]models.Student, name string ,newMarks int){
	student, found:=students[name]
	if found{
		student.Marks=newMarks
		students[name]=student
		fmt.Println("Marks uploaded")

	}else{
		fmt.Println("student details not found")
	}
}