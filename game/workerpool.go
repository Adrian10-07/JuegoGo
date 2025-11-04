package game

import (
	"context"
	"sync"
	"time"
)

const (
	defaultOffScreenY = 600
	defaultTickMS     = 25
)

// StartWorkerPool inicia N goroutines (workers) para procesar objetos.
func StartWorkerPool(ctx context.Context, wg *sync.WaitGroup, chs GameChannels, numWorkers int) {
	if numWorkers <= 0 {
		numWorkers = 1
	}

	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		startWorker(ctx, wg, i, chs)
	}
}

// startWorker lanza un worker con ID dado como una goroutine separada.
func startWorker(ctx context.Context, wg *sync.WaitGroup, workerID int, chs GameChannels) {
	go func() {
		defer wg.Done()
		workerLoop(ctx, workerID, chs)
	}()
}

// workerLoop procesa continuamente los objetos recibidos desde SpawnCh.
func workerLoop(ctx context.Context, workerID int, chs GameChannels) {
	for {
		select {
		case <-ctx.Done():
			return
		case obj := <-chs.SpawnCh:
			simulateFall(ctx, obj, chs)
		}
	}
}

// simulateFall actualiza la posición de los objetos y notifica su estado por canales.
func simulateFall(ctx context.Context, obj FallingObject, chs GameChannels) {
	ticker := time.NewTicker(defaultTickMS * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			obj.Y += obj.Speed

			select {
			case chs.UpdateCh <- obj:
			default:
			}

			if obj.Y > defaultOffScreenY {
				select {
				case chs.RemoveCh <- obj.ID:
				default:
				}
				return
			}
		}
	}
}
