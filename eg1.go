package main

import(
	"fmt"
	"sync"
)

func hello(){
	fmt.Println("Hello from a goroutine")
}


func main(){
	var wg sync.WaitGroup
	wg.Add(1)

	go func(){
		defer wg.Done()
		hello()
	}()

	wg.Wait()

}
