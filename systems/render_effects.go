package systems

import (
	"image/color"

	"galton-board/components"
	"galton-board/effects"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/yohamta/donburi"
	"github.com/yohamta/donburi/filter"
)

func RenderEffects(screen *ebiten.Image, world donburi.World) {
	query := donburi.NewQuery(filter.Contains(effects.Flash))
	for entry := range query.Iter(world) {
		pos := components.Position.Get(entry).Value
		f := effects.Flash.Get(entry)

		// Fade color based on life
		alpha := uint8(255 * (f.Life / 0.2))
		vector.DrawFilledCircle(screen, float32(pos.X), float32(pos.Y), 3.0, color.RGBA{255, 255, 0, alpha}, true)
	}
}
