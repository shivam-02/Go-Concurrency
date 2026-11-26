package main

import(
	"fmt"
	"sync"
	"sync/atomic"
)

type SynchronizedCounter struct{
	count int32
}

func(c *SynchronizedCounter) increment(){
	atomic.AddInt32(&c.count, 1)
}

func(c *SynchronizedCounter) getCount() int32{
	return atomic.LoadInt32(&c.count)
}

func main(){
	counter:=&SynchronizedCounter{}
	var wg sync.WaitGroup

	wg.Add(2)

	go func(){
		defer wg.Done()
		for i:=0;i<1000;i++{
			counter.increment()
		}
	}()

	go func(){
		defer wg.Done()
		for i:=0;i<1000;i++{
			counter.increment()
		}
	}()

	wg.Wait()
	fmt.Printf("Final count: %d\n", counter.getCount())
}
	


