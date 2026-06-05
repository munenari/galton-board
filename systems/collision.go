package systems

import (
	"galton-board/components"
	"galton-board/domain"
	"galton-board/resource"

	"github.com/yohamta/donburi"
	"github.com/yohamta/donburi/filter"
)

func CollisionSystem(world donburi.World, config *resource.SimConfig) {
	grid := domain.NewGrid(config.PinSpacing * 1.5)

	ballQuery := donburi.NewQuery(filter.Contains(components.Ball, components.Position, components.Velocity, components.Collider))
	pinQuery := donburi.NewQuery(filter.Contains(components.Pin, components.Position, components.Collider))

	// Insert pins into grid (they are static)
	for pinEntry := range pinQuery.Iter(world) {
		pPos := components.Position.Get(pinEntry).Value
		grid.Insert(pPos.X, pPos.Y, domain.EntityId(pinEntry.Entity()))
	}

	// Insert balls into grid (dynamic)
	for ballEntry := range ballQuery.Iter(world) {
		bPos := components.Position.Get(ballEntry).Value
		grid.Insert(bPos.X, bPos.Y, domain.EntityId(ballEntry.Entity()))
	}

	// Ball-Pin Collision
	for ballEntry := range ballQuery.Iter(world) {
		bPos := components.Position.Get(ballEntry).Value
		bVel := components.Velocity.Get(ballEntry).Value
		bRad := components.Collider.Get(ballEntry).Radius

		nearby := grid.GetNearby(bPos.X, bPos.Y)
		for _, id := range nearby {
			entry := world.Entry(donburi.Entity(id))
			if !entry.HasComponent(components.Pin) {
				continue
			}

			pPos := components.Position.Get(entry).Value
			pRad := components.Collider.Get(entry).Radius

			collided, normal := domain.CheckCollision(bPos, pPos, bRad, pRad)
			if collided {
				newVel := domain.ResolveCollision(bVel, normal, config.Restitution)
				components.Velocity.SetValue(ballEntry, components.VelocityData{Value: newVel})
				bPos = bPos.Add(normal.Mul((bRad + pRad) - domain.Vector2{X: bPos.X - pPos.X, Y: bPos.Y - pPos.Y}.Length()))
				components.Position.SetValue(ballEntry, components.PositionData{Value: bPos})
				bVel = newVel
			}
		}
	}

	// Ball-Ball Collision
	for ballEntry := range ballQuery.Iter(world) {
		b1Pos := components.Position.Get(ballEntry).Value
		b1Vel := components.Velocity.Get(ballEntry).Value
		b1Rad := components.Collider.Get(ballEntry).Radius

		nearby := grid.GetNearby(b1Pos.X, b1Pos.Y)
		for _, id := range nearby {
			entityId := donburi.Entity(id)
			if entityId == ballEntry.Entity() {
				continue
			}
			entry := world.Entry(entityId)
			if !entry.HasComponent(components.Ball) {
				continue
			}

			b2Pos := components.Position.Get(entry).Value
			b2Rad := components.Collider.Get(entry).Radius

			collided, normal := domain.CheckCollision(b1Pos, b2Pos, b1Rad, b2Rad)
			if collided {
				relativeVel := b1Vel.Sub(components.Velocity.Get(entry).Value)
				dot := relativeVel.Dot(normal)

				if dot < 0 {
					impulse := normal.Mul(dot * config.BallRestitution)

					newV1 := b1Vel.Sub(impulse)
					newV2 := components.Velocity.Get(entry).Value.Add(impulse)

					components.Velocity.SetValue(ballEntry, components.VelocityData{Value: newV1})
					components.Velocity.SetValue(entry, components.VelocityData{Value: newV2})
				}
			}
		}
	}
}
