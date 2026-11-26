package main

import "fmt"
import "sync"
import "time"

type ProducerConsumer struct{
	buffer chan int
}

func NewProducerConsumer(capacity int) *ProducerConsumer{
	return &ProducerConsumer{
		buffer:make(chan int, capacity),
	}
}

func(pc *ProducerConsumer) Produce(item int){
	pc.buffer <- item
}

func(pc *ProducerConsumer) Consume() int{
	return <-pc.buffer
}

func main(){
	pc:=NewProducerConsumer(5)
	var consoleMutex sync.Mutex
	var wg sync.WaitGroup
	// Producer goroutines
	wg.Add(1)
	go func(){
		defer wg.Done()
		for i:=0;i<10;i++{
			pc.Produce(1)
			consoleMutex.Lock()
			fmt.Printf("Produced:%d\n",i)
			consoleMutex.Unlock()
			time.Sleep(100*time.Millisecond)
		}
	}()

	wg.Add(1)
	go func(){
		defer wg.Done()
		for i:=10;i<20;i++{
			pc.Produce(i)
			consoleMutex.Lock()
			fmt.Printf("Produced: %d\n",i)
			consoleMutex.Unlock()
			time.Sleep(100*time.Millisecond)
		}
	}()
	
	// Consumer goroutines
	wg.Add(1)
	go func(){
		defer wg.Done()
		for i:=0;i<10;i++{
			item:=pc.Consume()
			consoleMutex.Lock()
			fmt.Printf("Consumed:%d\n",item)
			consoleMutex.Unlock()
			time.Sleep(150*time.Millisecond)
		}
	}()


	wg.Add(1)
    go func() {
        defer wg.Done()
        for i := 0; i < 10; i++ {
            item := pc.Consume()
            consoleMutex.Lock()
            fmt.Printf("Consumed: %d\n", item)
            consoleMutex.Unlock()
            time.Sleep(150 * time.Millisecond)
        }
    }()

	wg.Wait()
}

















