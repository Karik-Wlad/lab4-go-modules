package student

import (
	"builder"
	"fmt"
)

type Student struct {
	builder.Builder
	Grade int
	Id    uint64
	Kurs  int
}

func NewStudent(name string, age int, country string, pay int, speciality string, tired int, grade int, id uint64, kurs int) *Student {
	b := builder.NewBuilder(name, age, country, pay, speciality, tired)
	return &Student{*b, grade, id, kurs}
}

func (s *Student) Voice() {
	fmt.Printf("%s: Я студент-строитель, %d курс, ID: %d\n", s.Name, s.Kurs, s.Id)
}

func (s *Student) Study() {
	fmt.Printf("%s: Я учусь на %d курсе. Оценка была %d, ", s.Name, s.Kurs, s.Grade)
	s.Grade += 1
	if s.Grade > 10 {
		s.Grade = 10
	}
	fmt.Printf("стала %d\n", s.Grade)
}

func (s *Student) GetGrade() int {
	return s.Grade
}

func (s *Student) SetGrade(grade int) {
	if grade >= 1 && grade <= 10 {
		s.Grade = grade
	}
}

func (s *Student) GetID() uint64 {
	return s.Id
}

func (s *Student) GetKurs() int {
	return s.Kurs
}

func (s *Student) SetKurs(kurs int) {
	if kurs > 0 && kurs <= 5 {
		s.Kurs = kurs
	}
}

func (s *Student) NextKurs() {
	s.Kurs++
	fmt.Printf("%s перешёл на %d курс!\n", s.Name, s.Kurs)
}

func (s *Student) ShowInfo() {
	fmt.Printf("Студент: %s, возраст: %d, страна: %s, курс: %d, оценка: %d, специальность: %s, оклад: %d, усталость: %d, ID: %d\n",
		s.Name, s.Age, s.Country, s.Kurs, s.Grade, s.Speciality, s.Pay, s.Tired, s.Id)
}

func (s *Student) TakeExam() {
	fmt.Printf("%s сдаёт экзамен. ", s.Name)
	if s.Grade >= 4 {
		fmt.Println("Сдал!")
	} else {
		fmt.Println("Не сдал :(")
	}
}
