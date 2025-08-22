package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	c := fanIn(boring("joe"), boring("ann"))
    for i := 0; i < 10; i++ {
		fmt.Println(<-c)
	}
	fmt.Println("Run completed")
}

func fanIn(input1 <-chan string, input2 <-chan string) <-chan string {
	c := make(chan string)
	go func ()  {
		for {
			c <-<- input1
		}
	}()
	go func ()  {
		for {
			c <-<- input2
		}
	}()
	return  c
}

func boring(msg string) <-chan string {
	c := make(chan string)

	go func() {
		for i := 0; ; i++ {
			c <- fmt.Sprintf("%s %d", msg, i)
			time.Sleep(time.Duration(500+rand.Intn(1500)) * time.Millisecond)
		}
	}()
	return  c
}