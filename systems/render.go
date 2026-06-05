package systems

import (
	"image/color"

	"galton-board/components"
	"galton-board/resource"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/yohamta/donburi"
	"github.com/yohamta/donburi/filter"
)

func RenderSystem(screen *ebiten.Image, world donburi.World, config *resource.SimConfig, histogram *resource.Histogram) {
	// Draw Pins
	pinQuery := donburi.NewQuery(filter.Contains(components.Pin, components.Position, components.Collider))
	for entry := range pinQuery.Iter(world) {
		pos := components.Position.Get(entry).Value
		rad := components.Collider.Get(entry).Radius
		vector.DrawFilledCircle(screen, float32(pos.X), float32(pos.Y), float32(rad), color.White, true)
	}

	// Draw Balls
	ballQuery := donburi.NewQuery(filter.Contains(components.Ball, components.Position, components.Collider))
	for entry := range ballQuery.Iter(world) {
		pos := components.Position.Get(entry).Value
		rad := components.Collider.Get(entry).Radius
		vector.DrawFilledCircle(screen, float32(pos.X), float32(pos.Y), float32(rad), color.RGBA{0xCC, 0xAA, 0xFF, 0xFF}, true)
	}

	// Draw Histogram
	bucketWidth := config.ScreenWidth / float64(len(histogram.Buckets))
	maxCount := 0
	for _, count := range histogram.Buckets {
		if count > maxCount {
			maxCount = count
		}
	}

	// Normalize bar height relative to screen height (e.g., bottom 20% of screen)
	histHeightBase := config.ScreenHeight * 0.8
	maxBarHeight := config.ScreenHeight * 0.2

	for i, count := range histogram.Buckets {
		if count == 0 {
			continue
		}
		barH := (float64(count) / float64(maxCount)) * maxBarHeight
		x := float64(i) * bucketWidth
		vector.DrawFilledRect(screen, float32(x), float32(histHeightBase-barH), float32(bucketWidth), float32(barH), color.RGBA{0xAA, 0xFF, 0xAA, 0xFF}, true)
	}
}
