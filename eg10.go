package main

import "fmt"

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
	pc.Produce(2)
	pc.Produce(3)
	pc.Produce(1)
	a:=pc.Consume()
	b:=pc.Consume()
	c:=pc.Consume()
	fmt.Println(a,b,c)
}
