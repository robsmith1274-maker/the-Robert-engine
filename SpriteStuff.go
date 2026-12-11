package Robert

import (
	"fmt"
	"image/color"
	"log"
	"os"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

func (e *Engine) ChangeSprites(level, cts int, SpritePath, folderPath string) (*ebiten.Image, *ebiten.Image, *ebiten.Image) {
	if level == e.Level {
		return e.FLTS, e.RPG, e.RPG2
	}
	if !strings.HasSuffix(folderPath, "/") {
		folderPath += "/"
	}
	e.FLTS = e.LoadImageSafe(SpritePath)                                     //"AF/LAF/FTS.png"Sprite, path, folder path.
	e.RPG = e.LoadImageSafe(folderPath + "TSLL" + fmt.Sprint(cts) + ".png")  //"AF/LAF/RPG/TSLL" + fmt.Sprint(cts) + ".png"
	e.RPG2 = e.LoadImageSafe(folderPath + "TSDL" + fmt.Sprint(cts) + ".png") //"AF/LAF/RPG/TSLL" + fmt.Sprint(cts) + ".png"
	e.Level = level
	return e.FLTS, e.RPG, e.RPG2
}

func normalizePath(p string) string {
	p = strings.ReplaceAll(p, "\\", "/")
	if len(p) >= 2 && p[1] == ':' {
		p = p[3:]
	}
	p = strings.TrimLeft(p, "/")
	return p
}

func (e *Engine) LoadImageSafe(imagePath string) *ebiten.Image {
	imagePath = normalizePath(imagePath)
	fallbackPath := "AF/LAF/MTTS.png"

	if _, err := os.Stat(imagePath); err == nil {
		img, _, err := ebitenutil.NewImageFromFile(imagePath)
		if err == nil {
			return img
		}
	}
	if _, err := os.Stat(fallbackPath); err == nil {
		img, _, err := ebitenutil.NewImageFromFile(fallbackPath)
		if err == nil {
			return img
		}
	}
	img := ebiten.NewImage(16, 16)
	img.Fill(color.RGBA{255, 0, 255, 255})
	log.Printf("Warning: Loaded emergency placeholder for %s", imagePath)
	return img
}
