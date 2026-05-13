package main

import "fmt"

type WaitGroup struct {
	counter int
	sem     chan struct{}
}

func NewWaitGroup() *WaitGroup {
	return &WaitGroup{}
}

func (wg *WaitGroup) Add(delta int) {
	wg.counter = delta
	wg.sem = make(chan struct{}, delta)
}

func (wg *WaitGroup) Done() {
	if wg.sem == nil {
		panic("Done вызван без Add")
	}
	wg.sem <- struct{}{}
}

func (wg *WaitGroup) Wait() {
	if wg.sem == nil {
		panic("Wait вызван без Add")
	}
	for range wg.counter {
		<-wg.sem
	}
}

func main() {
	wg := NewWaitGroup()
	const workers = 3
	wg.Add(workers)

	for i := range workers {
		go func(n int) {
			defer wg.Done()
			fmt.Println("горутина", n, "завершилась")
		}(i)
	}

	wg.Wait()
	fmt.Println("все горутины завершились")
}
