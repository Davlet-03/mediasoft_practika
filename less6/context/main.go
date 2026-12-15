package main

import (
	"context"
	"fmt"
	"time"
)

type contextKey string

func main() {
	fmt.Println("=== РАБОТА С CONTEXT ===")

	// 1. Background
	fmt.Println("\n1. Background")

	background := context.Background()
	fmt.Println("Context создан:", background != nil)

	// 2. TODO
	fmt.Println("\n2. TODO")

	todo := context.TODO()
	fmt.Println("Context создан:", todo != nil)

	// 3. WithCancel
	fmt.Println("\n3. WithCancel")

	ctxCancel, cancel := context.WithCancel(context.Background())

	go func() {
		<-ctxCancel.Done()
		fmt.Println("Горутина остановлена:", ctxCancel.Err())
	}()

	cancel()
	time.Sleep(50 * time.Millisecond)

	// 4. WithTimeout
	fmt.Println("\n4. WithTimeout")

	ctxTimeout, cancelTimeout := context.WithTimeout(
		context.Background(),
		100*time.Millisecond,
	)
	defer cancelTimeout()

	<-ctxTimeout.Done()
	fmt.Println("Результат:", ctxTimeout.Err())

	// 5. WithDeadline
	fmt.Println("\n5. WithDeadline")

	deadline := time.Now().Add(100 * time.Millisecond)

	ctxDeadline, cancelDeadline := context.WithDeadline(
		context.Background(),
		deadline,
	)
	defer cancelDeadline()

	<-ctxDeadline.Done()
	fmt.Println("Результат:", ctxDeadline.Err())

	// 6. WithValue
	fmt.Println("\n6. WithValue")

	ctxValue := context.WithValue(
		context.Background(),
		contextKey("user"),
		"Davlet",
	)

	fmt.Println("Значение:", ctxValue.Value(contextKey("user")))

	fmt.Println("\nРабота с Context завершена.")
}
