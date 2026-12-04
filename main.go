package main

import (
	"flag"
	"fmt"
	"go_self-education/lessons"
)

func main() {
	// go run . -lesson <number>
	lesson := flag.Int("lesson", 0, "номер урока")
	flag.Parse()
	switch *lesson {
	case 82:
		lessons.RunLesson82()
	case 83:
		lessons.RunLesson83()
	case 84:
		lessons.RunLesson84()
	case 85:
		lessons.RunLesson85()
	case 86:
		lessons.RunLesson86()
	case 87:
		lessons.RunLesson87()
	case 88:
		lessons.RunLesson88()
	case 89:
		lessons.RunLesson89()
	case 90:
		lessons.RunLesson90()
	case 91:
		lessons.RunLesson91()
	case 9293:
		lessons.RunLessons9293()
	case 94:
		lessons.RunLesson94()
	case 95:
		lessons.RunLesson95()
	case 0:
		lessons.RunTest()
	default:
		fmt.Println("Такого урока нету")
	}
}
