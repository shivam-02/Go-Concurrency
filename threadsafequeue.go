package main

import(
	"fmt"
	"sync"
	"time"
)

type ThreadsafeQueue struct{
	mu sync.Mutex
	cond *sync.Cond
	queue [] int
}

func NewThreadsafeQueue() * ThreadsafeQueue{
	tsq:=&ThreadsafeQueue{
		queue:make([] int,0),
	}
	tsq.cond=sync.NewCond(&tsq.mu)
	return tsq
}

func(tsq *ThreadsafeQueue) Push(value int){
	tsq.mu.Lock()
	defer tsq.mu.Unlock()
	tsq.queue=append(tsq.queue, value)
	tsq.cond.Signal()
}

func(tsq *ThreadsafeQueue) WaitAndPop() int{
	tsq.mu.Lock()
	defer tsq.mu.Unlock()

	for len(tsq.queue)==0{
		tsq.cond.Wait()
	}
	value:=tsq.queue[0]
	tsq.queue=tsq.queue[1:]
	return value
}

func(tsq *ThreadsafeQueue) TryPop() (int, bool){
	tsq.mu.Lock()
	defer tsq.mu.Unlock()
	
	if len(tsq.queue)==0{
		return 0,false
	}
	value:=tsq.queue[0]
	tsq.queue=tsq.queue[1:]
	return value,true
}

func (tsq *ThreadsafeQueue) Empty() bool {
    tsq.mu.Lock()
    defer tsq.mu.Unlock()

    return len(tsq.queue) == 0
}

func main() {
    tsq := NewThreadsafeQueue()
    
    var wg sync.WaitGroup
    wg.Add(2)
    
    // Producer goroutine
    go func() {
        defer wg.Done()
        for i := 0; i < 10; i++ {
            tsq.Push(i)
            time.Sleep(100 * time.Millisecond)
        }
    }()
    
    // Consumer goroutine
    go func() {
        defer wg.Done()
        for i := 0; i < 10; i++ {
            value := tsq.WaitAndPop()
            fmt.Printf("Consumer got: %d\n", value)
        }
    }()
    
    wg.Wait()
}

