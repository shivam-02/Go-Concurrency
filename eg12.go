package main

import(
	"fmt"
	"os"
	"sync"
	"time"
)

type Logger struct{
	file *os.File
	mutex sync.Mutex
}

func NewLogger(filename string) (*Logger,error){
	file,err:=os.OpenFile(filename,os.O_APPEND|os.O_CREATE|os.O_WRONLY,0644)
	if err!=nil{
		return nil, fmt.Errorf("unable to open log file: %w",err)
	}
	return &Logger{file:file},nil
}

func(l *Logger) Log(message string) error{
	l.mutex.Lock()
	defer l.mutex.Unlock()

	if l.file==nil{
		return fmt.Errorf("log file is not open")
	}
	
	_,err:=fmt.Fprintln(l.file,message)
	if err!=nil{
		return fmt.Errorf("failed to write log:%w",err)
	}
	return nil
}

func(l *Logger) Close() error{
	l.mutex.Lock()
	defer l.mutex.Unlock()

	if l.file!=nil{
		return l.file.Close()
	}
	return nil
}

func main(){
	logger,err:=NewLogger("log.txt")
	if err!=nil{
		fmt.Println("Error:",err)
		return
	}
	defer logger.Close()

	var wg sync.WaitGroup
	wg.Add(2)

	go func(){
		defer wg.Done()
		for i:=0; i<10;i++{
			err:=logger.Log(fmt.Sprintf("Goroutine 1: Log message %d",i))
			if err!=nil{
				fmt.Println("Error logging:", err)
			}
			time.Sleep(100*time.Millisecond)
		}
	}()

	    go func() {
        defer wg.Done()
        for i := 0; i < 10; i++ {
            err := logger.Log(fmt.Sprintf("Goroutine 2: Log message %d", i))
            if err != nil {
                fmt.Println("Error logging:", err)
            }
            time.Sleep(100 * time.Millisecond)
        }
    }()

	wg.Wait()
}
	













