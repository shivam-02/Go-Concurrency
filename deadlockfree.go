package main

import (
    "fmt"
    "sync"
    "time"
)

var mtx1, mtx2 sync.Mutex

func goroutine1(wg *sync.WaitGroup) {
    defer wg.Done()
    
    mtx1.Lock()  // goroutine1 locks mtx1
    defer mtx1.Unlock()  // Ensure mtx1 is unlocked when function exits
    
    time.Sleep(100 * time.Millisecond)  // Simulate some work
    fmt.Println("Goroutine 1 trying to lock mtx2")
    
    mtx2.Lock()  // goroutine1 locks mtx2
    defer mtx2.Unlock()  // Ensure mtx2 is unlocked when function exits
    
    fmt.Println("Goroutine 1 acquired both locks")
}

func goroutine2(wg *sync.WaitGroup) {
    defer wg.Done()
    
    mtx1.Lock()  // goroutine2 locks mtx1
    defer mtx1.Unlock()  // Ensure mtx1 is unlocked when function exits
    
    time.Sleep(100 * time.Millisecond)  // Simulate some work
    fmt.Println("Goroutine 2 trying to lock mtx2")
    
    mtx2.Lock()  // goroutine2 locks mtx2
    defer mtx2.Unlock()  // Ensure mtx2 is unlocked when function exits
    
    fmt.Println("Goroutine 2 acquired both locks")
}

func main() {
    var wg sync.WaitGroup
    
    wg.Add(2)
    go goroutine1(&wg)
    go goroutine2(&wg)
    
    wg.Wait()
}
