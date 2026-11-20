package lessons

import "fmt"

/*
91. Default в операторе select
Default в операторе select выполняется, если никакой другой case не готов к выполнению.

Используйте default для попытки отправки или получения без блокировки:
select {
case i := <-c:
    // используем i
default:
    // получение из c вызвало бы блокировку
}
*/

/*
Задание
1. Создай буферизированный канал chan int на 2 элемента.
2. В цикле попробуй отправить в него числа от 1 до 5 без блокировки, через select с default. Если отправить не вышло, выведи, что число отброшено.
3. Затем в цикле читай из канала тоже без блокировки. Выводи прочитанные значения. Когда канал опустеет, выведи «пусто» и выйди из цикла.
*/

func RunLesson91() {
	channels := make(chan int, 2)

	for idx := 1; idx < 6; idx++ {
		//channels <- idx
		//fmt.Println("Положили число - channels <- ", idx)
		select {
		case channels <- idx:
			fmt.Println("Положили число - channels <- ", idx)
		default:
			fmt.Println("число отброшено")
		}
	}

	for {
		select {
		case vl := <-channels:
			fmt.Println("Получили число <- ", vl)
		default:
			fmt.Println("Пусто")
			return
		}
	}
}
