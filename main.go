package main

import "fmt"

func worker(ch chan int, workerId int) {
	for data := range ch {
		fmt.Printf("WorkerId: %d. Data: %d \n", workerId, data)
	}
}

func main() {
	var workersCount int
	fmt.Print("Введите количество воркеров: ")
	fmt.Scan(&workersCount)

	ch := make(chan int)

	for i := 0; i < workersCount; i++ {
		go worker(ch, i)
	}

	fmt.Printf("Запущено %d воркеров. \n", workersCount)

	var dataToCh int

	for {
		ch<-dataToCh
		dataToCh++
	}
}
