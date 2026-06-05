package systems

import (
	"galton-board/components"
	"galton-board/resource"

	"github.com/yohamta/donburi"
	"github.com/yohamta/donburi/filter"
)

func MoveSystem(world donburi.World, config *resource.SimConfig, deltaTime float64) {
	query := donburi.NewQuery(filter.Contains(components.Position, components.Velocity))
	for entry := range query.Iter(world) {
		pos := components.Position.Get(entry)
		vel := components.Velocity.Get(entry)

		// Velocity damping (air resistance / friction)
		vel.Value = vel.Value.Mul(config.Damping)

		// Gravity: Velocity.Y += Gravity * DeltaTime
		vel.Value.Y += config.Gravity * deltaTime
		// Position += Velocity * DeltaTime
		pos.Value = pos.Value.Add(vel.Value.Mul(deltaTime))

		components.Position.SetValue(entry, *pos)
		components.Velocity.SetValue(entry, *vel)
	}
}
