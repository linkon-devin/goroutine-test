package main

import (
	"fmt"
	"math/rand"
	"sync"
	"testing"
	"time"
)

func main() {
	// c := fanIn(boring("joe"), boring("ann"))
    // for i := 0; i < 10; i++ {
	// 	fmt.Println(<-c)
	// }
	// fmt.Println("Run completed")
	// times := 0
	// for {
	// 	times++
	// 	counter := packItems(0)
	// 	if counter != 2000 {
	// 		log.Fatalf("Should be 2000 %d on execution %d", counter, times)
	// 	}
	// }
	wg := sync.WaitGroup{}
	balls := make(chan string)
	wg.Add(2)
	go func ()  {
		defer wg.Done()
		throwBalls("red", balls)
	}()
	go func () {
		defer wg.Done()
		throwBalls("green", balls)
	}()
	go func ()  {
		wg.Wait()
		close(balls)
	}()

	for color := range balls {
		fmt.Println(color, "received!")
	}
	
}

func throwBalls(color string, balls chan string) {
	fmt.Printf("throwing the %s ball\n", color)
	balls <- color
}

func fanIn(input1 <-chan string, input2 <-chan string) <-chan string {
	c := make(chan string)
	go func ()  {
		for {
			select {
			case s := <-input1: c<-s
			case s := <-input2: c<-s
			}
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
func TestPackItems(t *testing.T) {
	totalItems := packItems(2000)
	expectedTotal := 2000
	if totalItems != expectedTotal {
		t.Errorf("Expected total: %d, Actual total: %d",
		expectedTotal, totalItems)
	}
}
func packItems(total int) int {
	const workers = 2
	const itemPerWorker = 1000

	var wg sync.WaitGroup
	itemPacked := 0

	for i := 0; i < workers; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()
			for j := 0; j < itemPerWorker; j++ {
			itemPacked = total
			itemPacked++
			total = itemPacked
			}
		}()
	}
	wg.Wait()
	return total
}