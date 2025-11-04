package game

import (
	"context"
	"image/color"
	"math/rand"
	"strconv"
	"sync"
	"time"
	

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// Configuración general del juego
type GameConfig struct {
	Width, Height int
	MaxObjects    int
}

// Estructura principal del juego
type Game struct {
	cfg       GameConfig
	chs       GameChannels
	wg        *sync.WaitGroup
	ctx       context.Context
	mu        sync.Mutex
	playerX   float64
	objects   map[int]FallingObject
	score     int
	lastGen   time.Time
	playerImg *ebiten.Image
	objectImg *ebiten.Image
}

// Crear nueva instancia del juego
func NewGame(cfg GameConfig, chs GameChannels, wg *sync.WaitGroup, ctx context.Context) *Game {
	// Crear las imágenes una sola vez (para evitar lag)
	playerImg := ebiten.NewImage(50, 20)
	playerImg.Fill(color.RGBA{0, 200, 0, 255})

	objectImg := ebiten.NewImage(15, 15)
	objectImg.Fill(color.RGBA{200, 0, 0, 255})

	return &Game{
		cfg:       cfg,
		chs:       chs,
		wg:        wg,
		ctx:       ctx,
		playerX:   float64(cfg.Width / 2),
		objects:   make(map[int]FallingObject),
		lastGen:   time.Now(),
		playerImg: playerImg,
		objectImg: objectImg,
	}
}

// Actualización del estado del juego
func (g *Game) Update() error {
	select {
	case <-g.ctx.Done():
		return context.Canceled
	default:
	}

	// Movimiento del jugador
	if ebiten.IsKeyPressed(ebiten.KeyLeft) {
		g.playerX -= 5
	}
	if ebiten.IsKeyPressed(ebiten.KeyRight) {
		g.playerX += 5
	}

	// Limitar posición del jugador
	if g.playerX < 0 {
		g.playerX = 0
	}
	if g.playerX > float64(g.cfg.Width-50) {
		g.playerX = float64(g.cfg.Width - 50)
	}

	// Generar nuevos objetos
	if time.Since(g.lastGen) > 800*time.Millisecond && len(g.objects) < g.cfg.MaxObjects {
		obj := NewFallingObject(rand.Intn(g.cfg.Width-20), 0)
		select {
		case g.chs.SpawnCh <- obj:
			g.mu.Lock()
			g.objects[obj.ID] = obj
			g.mu.Unlock()
			g.lastGen = time.Now()
		default:
		}
	}

	// Recibir múltiples actualizaciones sin bloquear
	tempObjects := make(map[int]FallingObject)
	for {
		select {
		case obj := <-g.chs.UpdateCh:
			tempObjects[obj.ID] = obj
		default:
			goto done
		}
	}
done:
	g.mu.Lock()
	for id, o := range tempObjects {
		g.objects[id] = o
	}
	g.mu.Unlock()

	// Recibir eliminaciones
	for {
		select {
		case id := <-g.chs.RemoveCh:
			g.mu.Lock()
			delete(g.objects, id)
			g.mu.Unlock()
		default:
			break
		}
		break
	}

	// Verificar colisiones (jugador vs objetos)
	g.mu.Lock()
	for id, obj := range g.objects {
		if !obj.Captured && g.checkCollision(obj) {
			obj.Captured = true
			g.objects[id] = obj
			g.score++
			// Notificar a los workers que eliminen el objeto
			select {
			case g.chs.RemoveCh <- id:
			default:
			}
		}
	}
	g.mu.Unlock()

	// Salir del juego con ESC
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		return context.Canceled
	}

	return nil
}

// Dibujo de elementos en pantalla
func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{30, 30, 30, 255})

	// Dibujar jugador
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(g.playerX, float64(g.cfg.Height-40))
	screen.DrawImage(g.playerImg, op)

	// Dibujar objetos
	g.mu.Lock()
	for _, obj := range g.objects {
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(obj.X, obj.Y)
		screen.DrawImage(g.objectImg, op)
	}
	score := g.score
	g.mu.Unlock()

	// Mostrar puntuación
	txt := "Score: " + strconv.Itoa(score)
	ebitenutil.DebugPrint(screen, txt)
}

// Tamaño de pantalla
func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return g.cfg.Width, g.cfg.Height
}

// checkCollision detecta si el objeto colisiona con el jugador
func (g *Game) checkCollision(obj FallingObject) bool {
	playerY := float64(g.cfg.Height - 60)
	playerW := 50.0

	return obj.Y >= playerY && obj.X > g.playerX-15 && obj.X < g.playerX+playerW
}
