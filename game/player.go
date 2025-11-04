package game

// Player representa la canasta.
type Player struct {
	X float64 // posición X
	Y float64 // posición Y
	Width  float64 // ancho del player
	Height float64 // alto del player
	Speed  float64 // velocidad de movimiento horizontal
}

//crea un player
func NewPlayer(screenWidth, screenHeight int) Player {
	return Player{
		X:      float64(screenWidth)/2 - 25,
		Y:      float64(screenHeight) - 40,
		Width:  50,
		Height: 20,
		Speed:  10,
	}
}

// Move aplica el desplazamiento horizontal respetando los límites [0, maxX]
func (p *Player) Move(dx float64, maxX float64) {
	p.X += dx
	if p.X < 0 {
		p.X = 0
	}
	if p.X > maxX {
		p.X = maxX
	}
}

// CollidesWith devuelve true si el player colisiona con el objeto dado.
func (p *Player) CollidesWith(o FallingObject) bool {
	ax1 := o.X
	ay1 := o.Y
	ax2 := o.X + 15
	ay2 := o.Y + 15

	bx1 := p.X
	by1 := p.Y
	bx2 := p.X + p.Width
	by2 := p.Y + p.Height

	return !(ax2 < bx1 || ax1 > bx2 || ay2 < by1 || ay1 > by2)
}
