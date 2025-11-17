package main

import "fmt"

func main13() {

	ch := make(chan int)

	go func() {
		ch <- 10
		ch <- 15
		ch <- 20
		close(ch)
	}()

	for e := range ch {
		fmt.Println("Channel value:", e)
	}

}
