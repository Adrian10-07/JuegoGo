package game

import (
	"math/rand"
	"sync/atomic"
)

// FallingObject representa los objetos que caen desde la parte superior de la pantalla.
type FallingObject struct {
	ID       int
	X, Y     float64
	Speed    float64
	Captured bool //indica si el objeto fue atrapado por el jugador
}

var globalID int32 = 0

// NewFallingObject crea un nuevo objeto con posición y velocidad aleatorias.
func NewFallingObject(x int, y int) FallingObject {
	id := int(atomic.AddInt32(&globalID, 1))
	return FallingObject{
		ID:       id,
		X:        float64(x),
		Y:        float64(y),
		Speed:    float64(rand.Intn(4)+2) + rand.Float64(),
		Captured: false,
	}
}

// GameChannels agrupa los canales usados para comunicar eventos del juego entre goroutines.
type GameChannels struct {
	SpawnCh  chan FallingObject // canal donde se envían nuevos objetos a procesar
	UpdateCh chan FallingObject // canal para actualizaciones de posición de objetos
	RemoveCh chan int           // canal para eliminar objetos (por captura o caída)
}

// NewGameChannels inicializa los canales del juego con buffers adecuados.
func NewGameChannels() GameChannels {
	return GameChannels{
		SpawnCh:  make(chan FallingObject, 20),
		UpdateCh: make(chan FallingObject, 50),
		RemoveCh: make(chan int, 50),
	}
}
