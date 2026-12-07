package Robert

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

func (e *Engine) SimpleTextBox(screen *ebiten.Image, x, y, x2, y2 int, msg string) {
	if e.CTB || !e.TBV {
		return
	}
	ebitenutil.DrawRect(screen, float64(x), float64(y), float64(x2-x), float64(y2-y), color.RGBA{255, 255, 255, 255})
	ebitenutil.DrawRect(screen, float64(x+2), float64(y+2), float64((x2-x)-4), float64((y2-y)-4), color.RGBA{0, 0, 0, 255})
	e.DrawWrappedText(screen, msg, 3, 503, 1280, 720, 24, color.White, "fonts/PixelOperator8.ttf")
}

func (e *Engine) CharacterPortraitTextBox(screen *ebiten.Image, x, y, x2, y2 int, msg string) {
	if !e.CTB || !e.TBV {
		return
	}
	SAB := 64
	ebitenutil.DrawRect(screen, float64(x), float64(y), float64(x2-x), float64(y2-y), color.RGBA{255, 255, 255, 255})
	ebitenutil.DrawRect(screen, float64(x+2), float64(y+2), float64((x2-x)-4), float64((y2-y)-4), color.RGBA{0, 0, 0, 255})
	ebitenutil.DrawRect(screen, float64(x+SAB), float64(y+SAB+2), float64((x2-x)-4), float64((y2-y)-4), color.RGBA{255, 255, 255, 255})
	e.DrawWrappedText(screen, msg, SAB+3, 503, y2-y-4, 720, 24, color.White, "fonts/PixelOperator8.ttf")
}
