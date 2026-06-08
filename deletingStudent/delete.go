package deletingStudent
import "fmt"
func DeleteStudent(students map[string]int,name string){
	//Delete code writtent here
	_,found:=students[name]
	if found{
		delete(students, name)
		fmt.Println("Student Deleted Successfully")
	}else{
		fmt.Println("Student not Found")
	}
}