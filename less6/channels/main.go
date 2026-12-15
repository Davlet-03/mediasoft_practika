package main

import (
	"fmt"
	"time"
)

// Проверка panic.
func checkPanic(name string, operation func()) {
	defer func() {
		if err := recover(); err != nil {
			fmt.Printf("%s: panic\n", name)
		}
	}()

	operation()
	fmt.Printf("%s: успешно\n", name)
}

// Проверка блокировки.
func checkBlocking(name string, operation func()) {
	done := make(chan struct{})

	go func() {
		operation()
		close(done)
	}()

	select {
	case <-done:
		fmt.Printf("%s: операция завершена\n", name)
	case <-time.After(200 * time.Millisecond):
		fmt.Printf("%s: блокировка\n", name)
	}
}

func main() {
	fmt.Println("=== РАБОТА С КАНАЛАМИ ===")

	// 1. Закрытие каналов.
	fmt.Println("\n--- close(c) ---")

	var nilChannel chan int

	checkPanic("Закрытие nil-канала", func() {
		close(nilChannel)
	})

	closedChannel := make(chan int)
	close(closedChannel)

	checkPanic("Повторное закрытие канала", func() {
		close(closedChannel)
	})

	openChannel := make(chan int)
	close(openChannel)
	fmt.Println("Закрытие открытого канала: успешно")

	// 2. Отправка данных.
	fmt.Println("\n--- c <- val ---")

	checkBlocking("Отправка в nil-канал", func() {
		nilChannel <- 10
	})

	checkPanic("Отправка в закрытый канал", func() {
		closedChannel <- 10
	})

	ch := make(chan int)

	go func() {
		ch <- 100
	}()

	fmt.Println("Отправка в открытый канал:", <-ch)

	checkBlocking("Отправка без получателя", func() {
		empty := make(chan int)
		empty <- 20
	})

	// 3. Получение данных.
	fmt.Println("\n--- val := <-c ---")

	checkBlocking("Чтение из nil-канала", func() {
		_ = <-nilChannel
	})

	value, ok := <-closedChannel
	fmt.Printf("Чтение из закрытого канала: value=%d, ok=%v\n", value, ok)

	readChannel := make(chan int, 1)
	readChannel <- 200

	fmt.Println("Чтение из открытого канала:", <-readChannel)

	checkBlocking("Чтение без отправителя", func() {
		empty := make(chan int)
		_ = <-empty
	})

	fmt.Println("\nПроверка каналов завершена.")
}
