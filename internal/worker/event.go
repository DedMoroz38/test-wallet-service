package worker

import (
	"fmt"
	"log"
	"sync"

	"github.com/DedMoroz38/test-wallet-service/internal/domain"
)

type Worker struct {
	events chan domain.TransactionEvent
	wg     sync.WaitGroup
}

func New(bufSize int) *Worker {
	return &Worker{events: make(chan domain.TransactionEvent, bufSize)}
}

func (w *Worker) Publish(e domain.TransactionEvent) {
	select {
	case w.events <- e:
	default:
	}
}

func (w *Worker) Start() {
	w.wg.Add(1)
	go func() {
		defer w.wg.Done()
		for e := range w.events {
			log.Printf("tx %s applied: %s %s %s, balance %s",
				e.TransactionID, e.Type,
				decimal(e.Amount), e.Currency,
				decimal(e.NewBalance),
			)
		}
	}()
}

func (w *Worker) Stop() {
	close(w.events)
}

func (w *Worker) Wait() {
	w.wg.Wait()
}

func decimal(minor int64) string {
	return fmt.Sprintf("%d.%02d", minor/100, minor%100)
}
