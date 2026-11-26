package main

import(
	"fmt"
	"sync"
)

type SynchronizedCounter struct{
	mutex sync.Mutex
	count int
}

func(sc *SynchronizedCounter) increment(){
	sc.mutex.Lock()
	defer sc.mutex.Unlock()
	sc.count++
}

func(sc *SynchronizedCounter) getCount() int{
	sc.mutex.Lock()
	defer sc.mutex.Unlock()
	return sc.count
}

func main(){
	counter:=&SynchronizedCounter{}
	var wg sync.WaitGroup
	wg.Add(2)

	go func(){
		defer wg.Done()
		for i:=0;i<10000;i++{
			counter.increment()
		}
	}()

	go func(){
		defer wg.Done()
		for i:=0; i<10000;i++{
			counter.increment()
		}
	}()

	wg.Wait()
	fmt.Println("Final count with synchronization:", counter.getCount())
}



