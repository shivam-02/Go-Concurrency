package main

import(
	"fmt"
	"sync"
)

var counter int

func increment(wg *sync.WaitGroup){
	defer wg.Done()
	for i:=0; i<10000; i++{
		counter++
	}
}

func main(){
	var wg sync.WaitGroup
	wg.Add(2)
	go increment(&wg)
	go increment(&wg)
	wg.Wait()
	fmt.Println("Final counter (without synchronization):", counter)
}
