package main

import(
	"fmt"
	"sync"
	"time"
)

var (
	printMutex sync.Mutex
	cv *sync.Cond
	ready bool
)


func printId(id int, wg *sync.WaitGroup){
	defer wg.Done()

	printMutex.Lock()
	for !ready{
		cv.Wait()
	}
	fmt.Printf("Goroutine %d\n",id)
	printMutex.Unlock()
}

func setReady(){
	time.Sleep(3*time.Second)
	printMutex.Lock()
	ready=true
	printMutex.Unlock()

	fmt.Println("Go routines are still waiting")
	cv.Broadcast()
}

func main(){
	cv=sync.NewCond(&printMutex)
	var wg sync.WaitGroup

	for i:=0;i<10;i++{
		wg.Add(1)
		go printId(i,&wg)
	}
	fmt.Println("Go routines are waiting for the condition to be met...")
	setReady()
	wg.Wait()
}




