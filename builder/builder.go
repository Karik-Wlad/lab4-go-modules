package builder

import (
	"fmt"
	"worker"
)

type Builder struct {
	worker.Worker
	Pay        int
	Speciality string
	Tired      int
}

func NewBuilder(name string, age int, country string, pay int, speciality string, tired int) *Builder {
	w := worker.NewWorker(name, age, country)
	return &Builder{*w, pay, speciality, tired}
}

func (b *Builder) Voice() {
	fmt.Printf("%s: Я строитель, специальность %s, оклад %d\n", b.Name, b.Speciality, b.Pay)
}

func (b *Builder) Build() {
	fmt.Printf("%s: Я строю дом! Усталость была %d, ", b.Name, b.Tired)
	b.Tired += 1
	fmt.Printf("теперь %d\n", b.Tired)
}

func (b *Builder) GetPay() int {
	return b.Pay
}

func (b *Builder) SetPay(pay int) {
	b.Pay = pay
}

func (b *Builder) GetSpeciality() string {
	return b.Speciality
}

func (b *Builder) SetSpeciality(spec string) {
	b.Speciality = spec
}

func (b *Builder) GetTired() int {
	return b.Tired
}

func (b *Builder) Rest() {
	fmt.Printf("%s: Строитель отдыхает. Усталость была %d, ", b.Name, b.Tired)
	b.Tired -= 2
	if b.Tired < 0 {
		b.Tired = 0
	}
	fmt.Printf("теперь %d\n", b.Tired)
}

func (b *Builder) Work() {
	fmt.Printf("%s: Строитель работает. ", b.Name)
	b.Tired += 2
	fmt.Printf("Усталость: %d\n", b.Tired)
}
