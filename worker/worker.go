package worker

import "fmt"

type Human interface {
	Voice()
	Work()
}

type Worker struct {
	Name    string
	Age     int
	Country string
}

func NewWorker(name string, age int, country string) *Worker {
	return &Worker{name, age, country}
}

func (w *Worker) Voice() {
	fmt.Printf("%s: Привет, я работяга из страны %s!\n", w.Name, w.Country)
}

func (w *Worker) Work() {
	fmt.Printf("%s: Я работаю...\n", w.Name)
}

func (w *Worker) Rest() {
	fmt.Printf("%s: Я отдыхаю после работы\n", w.Name)
}

func (w *Worker) GetName() string {
	return w.Name
}

func (w *Worker) SetName(name string) {
	w.Name = name
}

func (w *Worker) GetAge() int {
	return w.Age
}

func (w *Worker) SetAge(age int) {
	w.Age = age
}

func (w *Worker) GetCountry() string {
	return w.Country
}

func (w *Worker) SetCountry(country string) {
	w.Country = country
}
