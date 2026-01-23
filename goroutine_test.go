package gotutorial

import (
	"fmt"
	"runtime"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

/*
Only in and out channel
*/
// func OnlyIn(channel chan<- string) {

// }

// func OnlyOut(channel <-chan string) {

// }

func RunHelloWorld() {
	fmt.Println("INI HELLO WORLD")
}

func DisplayNumber(number int) {
	fmt.Println("Display", number)
}

type Result struct {
	URL      string
	Status   int
	BodySize int
	Duration time.Duration
	Error    error
}

// func fetchURL(url string, results chan <- Result, wg *sync.WaitGroup){
// 	start := time.Now()

// 	// fetch
// 	resp, err := http.Get(url)
// 	if err != nil {
// 		results <- Result{

// 		}
// 	}
// }

func TestGoroutine(t *testing.T) {
	go RunHelloWorld()
	fmt.Println("ehhh")

	// sleep / wait
	time.Sleep(1 * time.Second)

}

func TestManyGoroutine(t *testing.T) {
	for i := 0; i < 10000; i++ {
		go DisplayNumber(i)
	}

	time.Sleep(1 * time.Second)
}

func TestCreateChannel(t *testing.T) {
	channel := make(chan string)
	defer close(channel)

	go func() {
		time.Sleep(2 * time.Second)
		// send data to channel
		channel <- "YOGZZZ"
		fmt.Println("finish send data to channel")
	}()

	data := <-channel
	fmt.Println(data)

	time.Sleep(5 * time.Second)

}

func GiveMeResponse(channel chan string) {
	time.Sleep(2 * time.Second)
	channel <- "UHUYYYY"
}

func TestChannelAsParameter(t *testing.T) {

	// by default, buffered channel is 0
	channel := make(chan string)

	go GiveMeResponse(channel)

	data := <-channel
	fmt.Println(data)
	close(channel)
}

func TestRangeChannel(t *testing.T) {
	channel := make(chan string)

	go func() {
		for i := 0; i < 10; i++ {
			channel <- fmt.Sprintf("Loop ke %v", strconv.Itoa(i))
		}
		close(channel)
	}()

	// for range just for one channel
	for data := range channel {
		fmt.Println(data)
	}

}

func TestSelectChannel(t *testing.T) {
	channel1 := make(chan string)
	channel2 := make(chan string)
	defer close(channel1)
	defer close(channel2)

	go GiveMeResponse(channel1)
	go GiveMeResponse(channel2)

	var counter int
	for {
		select {
		case data := <-channel1:
			fmt.Println("DATA FROM CHANNEL 1", data)
			counter++
		case data := <-channel2:
			fmt.Println("DATA FROM CHANNEL 2", data)
			counter++
		default:
			fmt.Println("WAITING DATA")
		}

		if counter == 2 {
			break
		}

	}
}

// Sample Race Condition
// Problem in Race Condition, to solve using mutex(mutual exclusion)
// mutex is lock variable, only one go routine can access the variable
func TestRaceCondition(t *testing.T) {
	var x = 0
	var mutex sync.Mutex
	for i := 0; i < 1000; i++ {
		go func() {
			for j := 0; j < 100; j++ {
				mutex.Lock()
				x = x + 1
				mutex.Unlock()
			}
		}()
	}

	time.Sleep(3 * time.Second)
	fmt.Println("Counter = ", x)
}

type UserBalance struct {
	sync.Mutex
	Name    string
	Balance int
}

func (u *UserBalance) Lock() {
	u.Mutex.Lock()
}

func (u *UserBalance) Unlock() {
	u.Mutex.Unlock()
}

func (u *UserBalance) Change(amount int) {
	u.Balance += amount
}

func Transfer(u1 *UserBalance, u2 *UserBalance, amount int) {
	u1.Lock()
	fmt.Println("Lock u1", u1.Name)
	u1.Change(-amount)

	// simulation latency
	time.Sleep(1 * time.Second)

	u2.Lock()
	fmt.Println("Lock u2", u2.Name)
	u2.Change(amount)

	time.Sleep(1 * time.Second)
	u1.Unlock()
	u2.Unlock()

}

// Deadlock, ex: goroutine 1 wait goroutine 2, vice verse
func TestDeadlock(t *testing.T) {
	u1 := UserBalance{
		Name:    "Rudy",
		Balance: 10000,
	}
	u2 := UserBalance{
		Name:    "Andi",
		Balance: 2000,
	}

	go Transfer(&u1, &u2, 1000)
	go Transfer(&u2, &u1, 50000)

}

func RunAsync(wg *sync.WaitGroup, i int) {
	defer wg.Done()

	wg.Add(1)

	fmt.Println("hellow", i)

}

// waitgroup to know, its goroutine complete or not
func TestWaitGroup(t *testing.T) {
	var wg sync.WaitGroup

	for i := range 100 {
		go func() {
			RunAsync(&wg, i)
		}()
	}

	wg.Wait()
	fmt.Println("Its Done")

}

// Pool, implmentation design pattern object pool pattern
// safety from race condition
func TestPool(t *testing.T) {
	pool := sync.Pool{
		New: func() any { //pool with init data if empty
			return "NEYU"
		},
	}
	var wg sync.WaitGroup

	pool.Put("Ekuy")
	pool.Put("Kurniawuy")
	pool.Put("Khanneduy")

	for i := range 10 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			data := pool.Get()
			fmt.Println(i, data) // if not using new in pool, sometimes data nil
			pool.Put(data)
		}()
	}

	wg.Wait()
	fmt.Println("Finish")

}

// same as map, but safety from race condition
type Watch struct {
	Name  string
	Price int
}

func TestSyncMap(t *testing.T) {
	var smap sync.Map
	var wg sync.WaitGroup

	for i := range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			watch := Watch{
				Name: "Rolex Series " + strconv.Itoa(i),
			}
			smap.Store(watch.Name, watch)
		}()
	}

	wg.Wait()

	smap.Range(func(key, value any) bool {
		fmt.Println(key, ":", value)
		return true
	})

	fmt.Println("Finishzz")
}

// atomic, alternative concurent for primitive data
func TestAtomic(t *testing.T) {
	var x int64
	var wg sync.WaitGroup

	for i := range 1000 {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			for j := range 100 {
				fmt.Println(j)
				atomic.AddInt64(&x, int64(1))
			}
		}(i)
	}

	wg.Wait()

	fmt.Println("Counter = ", x)
}

// Timer,
func TestTimer(t *testing.T) {
	fmt.Println("CPU", runtime.NumCPU())
	fmt.Println("Thread", runtime.GOMAXPROCS(-1))
	fmt.Println("Goroutine", runtime.NumGoroutine())
}
