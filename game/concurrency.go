package game

import (
	"context"
	"math/rand"
	"time"
)

// StartSpawner genera objetos periódicamente y los envía al canal spawnCh.
// - ctx: para terminar de forma ordenada
// - spawnCh: canal donde se envían los objetos a procesar por el worker pool
// - screenW: ancho de pantalla para la generación aleatoria de X
// - interval: duración entre generados
func StartSpawner(ctx context.Context, spawnCh chan<- FallingObject, screenW int, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			// Generar uno o varios objetos
			idObj := NewFallingObject(rand.Intn(screenW-20), 0)
			safeSendSpawn(spawnCh, idObj)

			// Ráfagas aleatorias: a veces generar un extra
			if rand.Intn(5) == 0 {
				extra := NewFallingObject(rand.Intn(screenW-20), 0)
				safeSendSpawn(spawnCh, extra)
			}
		}
	}
}

// safeSendSpawn intenta enviar al canal sin bloquear. Si el canal está lleno, descarta.
// Esto evita que el spawner quede bloqueado cuando la pipeline está saturada.
func safeSendSpawn(ch chan<- FallingObject, obj FallingObject) {
	select {
	case ch <- obj:
	default:
		// canal lleno: descartamos para no bloquear
	}
}