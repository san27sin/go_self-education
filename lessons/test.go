package lessons

import "fmt"

type F struct {
	value string
}

type k interface {
	method()
}

func (f F) method() {
	f.value = "x"
}

func uu(t k) {
	t.method()
}

func RunTest() {
	t := &F{value: "1"}
	// t.method()
	uu(t)
	fmt.Println(t.value)
}
