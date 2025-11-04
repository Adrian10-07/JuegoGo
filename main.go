package main

import (
	"context"
	"log"
	"sync"

	"catch_falling_objects/game"
	"github.com/hajimehoshi/ebiten/v2"
)

func main() {
	// Crear contexto con cancelación
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	// Canales de comunicación entre goroutines
	chs := game.NewGameChannels()
	// WaitGroup para sincronización
	var wg sync.WaitGroup
	// Configuración del juego
	cfg := game.GameConfig{
		Width:     640,
		Height:    480,
		MaxObjects: 10,
	}
	// Crear instancia del juego
	g := game.NewGame(cfg, chs, &wg, ctx)

	// Iniciar pool de workers concurrentes
	game.StartWorkerPool(ctx, &wg, chs, 4)
	// Ejecutar Ebiten (motor gráfico)
	ebiten.SetWindowSize(cfg.Width, cfg.Height)
	ebiten.SetWindowTitle("Catch the Falling Objects (Go + Ebiten + Concurrencia)")
	if err := ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}
	// Esperar cierre ordenado de goroutines
	wg.Wait()
}
