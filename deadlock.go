package main


import(
	"fmt"
	"sync"
	"time"
)

var mtx1, mtx2 sync.Mutex

func goroutine1(wg *sync.WaitGroup){
	defer wg.Done()

	mtx1.Lock() // goroutine1 locks mtx1
	time.Sleep(100*time.Millisecond)
	fmt.Println("Goroutine 1 trying to lock mtx2")
	mtx2.Lock()
	fmt.Println("Goroutine 1  accquired both locks")
	mtx2.Unlock()
	mtx1.Unlock()
}

func goroutine2(wg *sync.WaitGroup){
	defer wg.Done()

	mtx2.Lock() // goroutine2 locks mtx2
	time.Sleep(100*time.Millisecond)
	mtx1.Lock()  // goroutine2 tries to lock mtx1
    fmt.Println("Goroutine 2 acquired both locks")
    mtx1.Unlock()
    mtx2.Unlock()
}

func main(){
	var wg sync.WaitGroup

	wg.Add(2)
	
	go goroutine1(&wg)
	go goroutine2(&wg)

	wg.Wait()

}
	







