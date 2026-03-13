package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// func fetchStatus(url string) {
// 	time.Sleep(500 * time.Millisecond)
// 	fmt.Printf("feteched for %s \n", url)
// }

func printHello(i int, wg *sync.WaitGroup) {
	defer wg.Done()
	min := 100
	max := 500
	randomNum := rand.Intn(max-min+1) + min
	fmt.Printf("Hello from %d \n", i)
	time.Sleep(time.Duration(randomNum) * time.Millisecond)
}
func main() {
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go printHello(i, &wg)
	}
	fmt.Println("Request initiated ")
	wg.Wait()
	fmt.Println("Done")
}
