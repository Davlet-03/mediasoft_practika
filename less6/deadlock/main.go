package main

import (
	"fmt"
	"sync"
	"time"
)

func demonstrate(name string, operation func()) {
	done := make(chan struct{})

	go func() {
		operation()
		close(done)
	}()

	select {
	case <-done:
		fmt.Println(name, "- операция завершена")
	case <-time.After(200 * time.Millisecond):
		fmt.Println(name, "- обнаружена блокировка (deadlock)")
	}
}

func main() {
	fmt.Println("=== ПРИМЕРЫ DEADLOCK ===")

	// 1. Чтение из nil-канала.
	fmt.Println("\n1. Чтение из nil-канала")

	var ch chan int

	demonstrate("Чтение", func() {
		<-ch
	})

	// 2. Запись без получателя.
	fmt.Println("\n2. Запись без получателя")

	demonstrate("Отправка", func() {
		channel := make(chan int)
		channel <- 10
	})

	// 3. Взаимная блокировка двух горутин.
	fmt.Println("\n3. Взаимное ожидание горутин")

	demonstrate("Две горутины", func() {
		first := make(chan int)
		second := make(chan int)

		var wg sync.WaitGroup
		wg.Add(2)

		go func() {
			defer wg.Done()
			first <- <-second
		}()

		go func() {
			defer wg.Done()
			second <- <-first
		}()

		wg.Wait()
	})

	// 4. WaitGroup без Done.
	fmt.Println("\n4. WaitGroup без Done")

	demonstrate("Ожидание WaitGroup", func() {
		var wg sync.WaitGroup
		wg.Add(1)
		wg.Wait()
	})

	fmt.Println("\nДемонстрация завершена.")
}
