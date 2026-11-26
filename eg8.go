package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

type LockFreeComplexCounter struct{
	count int64
}

func(c *LockFreeComplexCounter) ComplexOperation(){
	for{
		current:=atomic.LoadInt64(&c.count)
		newValue:=c.computeNewValue(current)
		if atomic.CompareAndSwapInt64(&c.count,current,newValue){
			break
		}
	}
}

func(c *LockFreeComplexCounter) GetCount() int64{
	return atomic.LoadInt64(&c.count)
}

func(c *LockFreeComplexCounter) computeNewValue(currentValue int64) int64{
	return currentValue+(currentValue%100)+1
}

func main(){
	counter:=&LockFreeComplexCounter{}
	const numGoroutines=10
	const operationsPerGoroutine=100

	var wg sync.WaitGroup
	wg.Add(numGoroutines)
	
	for i:=0;i<numGoroutines;i++{
		go func(){
			defer wg.Done()
			for j:=0; j<operationsPerGoroutine;j++{
				counter.ComplexOperation()
			}
		}()
	}

	wg.Wait()

	fmt.Printf("Final count after complex operations: %d\n",counter.GetCount())
}







