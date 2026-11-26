package main

import(
	"fmt"
	"sync"
	"time"
)


func runTask(name string, wg *sync.WaitGroup){
	defer wg.Done()
	fmt.Println("Running",name)
}

func main(){
	var wg sync.WaitGroup
	wg.Add(2)
	go runTask("Go routine-1",&wg)
	go runTask("Go routine-2",&wg)
	
	wg.Add(1)
	go func(){
		defer wg.Done()
		time.Sleep(1*time.Second)
		fmt.Println("Anonymous goroutine")
	}()

	wg.Wait()
	fmt.Println("End")
	time.Sleep(1*time.Second)
}
