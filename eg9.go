package main


import(
	"fmt"
	"sync"
)

var m1 sync.Mutex

func main(){
	funcA()
}

func funcA(){
	m1.Lock()
	defer m1.Unlock()
	funcB()
}

func funcB(){
	if m1.TryLock(){
		defer m1.Unlock()
		fmt.Println("funcB is running")
	}else{
		fmt.Println("funcB could not acquire lock")
	}
}


