package effects

import (
	"galton-board/components"
	"galton-board/domain"
	"github.com/yohamta/donburi"
	"github.com/yohamta/donburi/filter"
)

type FlashData struct {
	Life float64 // Time remaining in seconds
}

var Flash = donburi.NewComponentType[FlashData]()

func SpawnFlash(world donburi.World, x, y float64) {
	entity := world.Create(components.Position, Flash)
	entry := world.Entry(entity)

	components.Position.SetValue(entry, components.PositionData{Value: domain.Vector2{X: x, Y: y}})
	Flash.SetValue(entry, FlashData{Life: 0.2})
}

func UpdateFlashes(world donburi.World, deltaTime float64) {
	query := donburi.NewQuery(filter.Contains(Flash))
	for entry := range query.Iter(world) {
		f := Flash.Get(entry)
		f.Life -= deltaTime
		if f.Life <= 0 {
			world.Remove(entry.Entity())
		} else {
			Flash.SetValue(entry, *f)
		}
	}
}
