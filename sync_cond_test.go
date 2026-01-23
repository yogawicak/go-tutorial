package gotutorial

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

// Example 1: Bounded Queue with Producer-Consumer Pattern
type BoundedQueue struct {
	mu       sync.Mutex
	notEmpty *sync.Cond
	notFull  *sync.Cond
	items    []interface{}
	capacity int
}

func NewBoundedQueue(capacity int) *BoundedQueue {
	q := &BoundedQueue{
		items:    make([]interface{}, 0, capacity),
		capacity: capacity,
	}
	q.notEmpty = sync.NewCond(&q.mu)
	q.notFull = sync.NewCond(&q.mu)
	return q
}

func (q *BoundedQueue) Enqueue(item interface{}) {
	q.mu.Lock()
	defer q.mu.Unlock()

	// Wait while queue is full
	for len(q.items) >= q.capacity {
		fmt.Println("Queue full, producer waiting...")
		q.notFull.Wait()
	}

	q.items = append(q.items, item)
	fmt.Printf("Enqueued: %v (size: %d)\n", item, len(q.items))

	// Signal that queue is not empty
	q.notEmpty.Signal()
}

func (q *BoundedQueue) Dequeue() interface{} {
	q.mu.Lock()
	defer q.mu.Unlock()

	// Wait while queue is empty
	for len(q.items) == 0 {
		fmt.Println("Queue empty, consumer waiting...")
		q.notEmpty.Wait()
	}

	item := q.items[0]
	q.items = q.items[1:]
	fmt.Printf("Dequeued: %v (size: %d)\n", item, len(q.items))

	// Signal that queue is not full
	q.notFull.Signal()
	return item
}

// Example 2: Event Broadcaster
// Multiple goroutines wait for an event to occur
type EventBroadcaster struct {
	mu      sync.Mutex
	cond    *sync.Cond
	ready   bool
	message string
}

func NewEventBroadcaster() *EventBroadcaster {
	eb := &EventBroadcaster{}
	eb.cond = sync.NewCond(&eb.mu)
	return eb
}

func (eb *EventBroadcaster) Wait() string {
	eb.mu.Lock()
	defer eb.mu.Unlock()

	// Wait until ready
	for !eb.ready {
		eb.cond.Wait()
	}
	return eb.message
}

func (eb *EventBroadcaster) Broadcast(msg string) {
	eb.mu.Lock()
	defer eb.mu.Unlock()

	eb.ready = true
	eb.message = msg

	// Wake up ALL waiting goroutines
	eb.cond.Broadcast()
	fmt.Printf("Broadcasted: %s\n", msg)
}

// Example 3: Worker Pool with Task Queue
type WorkerPool struct {
	mu         sync.Mutex
	taskReady  *sync.Cond
	shutdown   *sync.Cond
	tasks      []Task
	workers    int
	activeJobs int
	isShutdown bool
}

type Task struct {
	ID   int
	Name string
}

func NewWorkerPool(numWorkers int) *WorkerPool {
	wp := &WorkerPool{
		tasks:   make([]Task, 0),
		workers: numWorkers,
	}
	wp.taskReady = sync.NewCond(&wp.mu)
	wp.shutdown = sync.NewCond(&wp.mu)
	return wp
}

func (wp *WorkerPool) Start() {
	for i := 0; i < wp.workers; i++ {
		go wp.worker(i)
	}
}

func (wp *WorkerPool) worker(id int) {
	for {
		wp.mu.Lock()

		// Wait for task or shutdown
		for len(wp.tasks) == 0 && !wp.isShutdown {
			wp.taskReady.Wait()
		}

		if wp.isShutdown && len(wp.tasks) == 0 {
			wp.mu.Unlock()
			fmt.Printf("Worker %d shutting down\n", id)
			return
		}

		// Get task
		task := wp.tasks[0]
		wp.tasks = wp.tasks[1:]
		wp.activeJobs++
		wp.mu.Unlock()

		// Process task
		fmt.Printf("Worker %d processing task %d: %s\n", id, task.ID, task.Name)
		time.Sleep(100 * time.Millisecond) // Simulate work

		wp.mu.Lock()
		wp.activeJobs--
		if wp.activeJobs == 0 && len(wp.tasks) == 0 {
			wp.shutdown.Signal()
		}
		wp.mu.Unlock()
	}
}

func (wp *WorkerPool) Submit(task Task) {
	wp.mu.Lock()
	defer wp.mu.Unlock()

	wp.tasks = append(wp.tasks, task)
	wp.taskReady.Signal() // Wake up one worker
}

func (wp *WorkerPool) Shutdown() {
	wp.mu.Lock()
	wp.isShutdown = true
	wp.taskReady.Broadcast() // Wake up all workers
	wp.mu.Unlock()
}

func (wp *WorkerPool) Wait() {
	wp.mu.Lock()
	defer wp.mu.Unlock()

	// Wait until all tasks complete
	for wp.activeJobs > 0 || len(wp.tasks) > 0 {
		wp.shutdown.Wait()
	}
}

// Demonstrations
func TestSyncCode(t *testing.T) {
	fmt.Println("=== Example 1: Bounded Queue ===")
	queue := NewBoundedQueue(3)
	var wg sync.WaitGroup

	// Producer
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 1; i <= 5; i++ {
			queue.Enqueue(fmt.Sprintf("Item-%d", i))
			time.Sleep(100 * time.Millisecond)
		}
	}()

	// Consumer
	wg.Add(1)
	go func() {
		defer wg.Done()
		time.Sleep(300 * time.Millisecond) // Start consuming after delay
		for i := 0; i < 5; i++ {
			queue.Dequeue()
			time.Sleep(200 * time.Millisecond)
		}
	}()

	wg.Wait()

	fmt.Println("\n=== Example 2: Event Broadcaster ===")
	broadcaster := NewEventBroadcaster()

	// Multiple listeners waiting for event
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			msg := broadcaster.Wait()
			fmt.Printf("Listener %d received: %s\n", id, msg)
		}(i)
	}

	time.Sleep(500 * time.Millisecond)
	broadcaster.Broadcast("Server is ready!")
	wg.Wait()

	fmt.Println("\n=== Example 3: Worker Pool ===")
	pool := NewWorkerPool(3)
	pool.Start()

	// Submit tasks
	for i := 1; i <= 5; i++ {
		pool.Submit(Task{ID: i, Name: fmt.Sprintf("Task-%d", i)})
	}

	pool.Wait()
	pool.Shutdown()
	time.Sleep(200 * time.Millisecond) // Let workers shut down

	fmt.Println("\nAll examples completed!")
}
