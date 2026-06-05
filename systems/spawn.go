package systems

import (
	"math/rand"

	"galton-board/components"
	"galton-board/domain"
	"galton-board/resource"

	"github.com/yohamta/donburi"
)

var spawnTimer float64 = 0

func SpawnSystem(world donburi.World, config *resource.SimConfig, deltaTime float64) {
	spawnTimer += deltaTime
	if spawnTimer >= 0.1 { // 0.1秒に1回スポーン (速度を落とした)
		spawnTimer = 0
		entity := world.Create(components.Ball, components.Position, components.Velocity, components.Collider)
		entry := world.Entry(entity)

		components.Position.SetValue(entry, components.PositionData{
			Value: domain.Vector2{
				X: config.ScreenWidth/2 + (rand.Float64()*2-1)*config.SpawnNoise,
				Y: 0,
			},
		})
		components.Velocity.SetValue(entry, components.VelocityData{
			Value: domain.Vector2{X: 0, Y: 0},
		})
		components.Collider.SetValue(entry, components.ColliderData{
			Radius: config.BallRadius,
		})
	}
}
