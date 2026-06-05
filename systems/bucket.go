package systems

import (
	"galton-board/components"
	"galton-board/event"
	"galton-board/resource"

	"github.com/yohamta/donburi"
	"github.com/yohamta/donburi/filter"
)

func BucketSystem(world donburi.World, config *resource.SimConfig, histogram *resource.Histogram, eventBus chan<- event.BallDroppedEvent) {
	query := donburi.NewQuery(filter.Contains(components.Ball, components.Position))
	for entry := range query.Iter(world) {
		pos := components.Position.Get(entry).Value

		// Check if ball reached the bottom (e.g., near screen height - some margin)
		if pos.Y >= config.ScreenHeight-20 {
			// Calculate bucket index based on X coordinate
			bucketWidth := config.ScreenWidth / float64(len(histogram.Buckets))
			idx := int(pos.X / bucketWidth)
			if idx < 0 {
				idx = 0
			} else if idx >= len(histogram.Buckets) {
				idx = len(histogram.Buckets) - 1
			}

			// Update histogram
			histogram.Buckets[idx]++

			// Publish event
			eventBus <- event.BallDroppedEvent{BucketIndex: idx}

			// Remove entity
			world.Remove(entry.Entity())
		}
	}
}
