package main

import (
	"fmt"
	"student"
)

func main() {
	stud1 := student.NewStudent("Саша", 19, "BELARUS", 300, "GEODESIST", 3, 3, 1234, 4)

	fmt.Println("Привет", stud1.Name, ", возраст", stud1.Age, ", страна", stud1.Country, ", зарплата", stud1.Pay, ", специальность", stud1.Speciality, ", усталость 1-10", stud1.Tired, ", оценка 1-10", stud1.Grade, ", id студента", stud1.Id, ", курс студента", stud1.Kurs)

	stud1.ShowInfo()
	stud1.Study()
	stud1.Build()
	stud1.Rest()
	stud1.TakeExam()
	stud1.NextKurs()
	stud1.Voice()
}
