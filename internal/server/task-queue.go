package server

// TaskQueue, verilen işleri worker goroutine'lerinde çalıştırır. Tek worker ile
// işler Enqueue sırasına göre yürür.
type TaskQueue struct {
	tasks chan func()
}

func NewTaskQueue(workerCount int) *TaskQueue {
	tq := &TaskQueue{
		tasks: make(chan func(), 100),
	}
	for i := 0; i < workerCount; i++ {
		go tq.worker()
	}
	return tq
}

func (tq *TaskQueue) worker() {
	for task := range tq.tasks {
		task()
	}
}

// Enqueue, işi kuyruğa ekler; kuyruk doluysa yer açılana kadar bekler.
// Bir iş kendi kuyruğuna Enqueue yapmamalıdır.
func (tq *TaskQueue) Enqueue(task func()) {
	tq.tasks <- task
}
