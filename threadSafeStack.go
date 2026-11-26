package main

import(
	"fmt"
	"sync"
)

type ThreadsafeStack struct{
	data[] int
	mu sync.Mutex
}

func(s *ThreadsafeStack) Push(value int){
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data=append(s.data,value)
}

func(s *ThreadsafeStack) Pop() (int,error){
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.data)==0{
		return 0, fmt.Errorf("stack is empty")
	}
	value:=s.data[len(s.data)-1]
	s.data=s.data[:len(s.data)-1]
	return value,nil
}

func(s *ThreadsafeStack) Empty() bool{
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.data)==0
}

func main(){
	stack:=&ThreadsafeStack{}
	var wg sync.WaitGroup

	for i:=0;i<10;i++{
		wg.Add(1)
		go func(val int){
			defer wg.Done()
			stack.Push(val)
			fmt.Printf("Pushed: %d\n",val)
		}(i)

	for i:=0;i<10;i++{
		wg.Add(1)
		go func(){
			defer wg.Done()
			value,err:=stack.Pop()
			if err!=nil{
				fmt.Printf("Error popping: %v\n",err)
				return
			}
			fmt.Printf("Popped: %d\n",value)
		}()
	}
	wg.Wait()
}
}
