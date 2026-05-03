package worker

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/burakkuru5534/order-processing-system/domain"
	"github.com/burakkuru5534/order-processing-system/service"
)

type WPool struct {
	queue   chan domain.Order
	service service.OrderService
	wg      sync.WaitGroup
	workers int
}

func NewWorkerPool(workers int, buffer int, service service.OrderService) *WPool {
	return &WPool{
		queue:   make(chan domain.Order, buffer),
		service: service,
		workers: workers,
	}
}

func (wp *WPool) Start(ctx context.Context) {

	for i := 0; i < wp.workers; i++ {
		wp.wg.Add(1)
		go func(workerID int) {
			defer wp.wg.Done()
			for {
				select {
				case <-ctx.Done():
					fmt.Println("worker stopped:", workerID)
					return
				case order := <-wp.queue:
					wp.process(order, workerID)
				}
			}
		}(i)
	}
}

func (wp *WPool) process(order domain.Order, workerID int) {

	fmt.Printf("worker %d processing order %d\n", workerID, order.ID)

	// simulate IO / DB / external API
	time.Sleep(500 * time.Millisecond)

	order.Status = domain.OrderDone

	wp.service.CreateOrder(order)
}

func (wp *WPool) Submit(order domain.Order) {
	wp.queue <- order
}

func (wp *WPool) Stop() {
	close(wp.queue)
	wp.wg.Wait()
}
