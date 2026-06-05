package main

import (
	"log"

	"galton-board/components"
	"galton-board/domain"
	"galton-board/effects"
	"galton-board/event"
	"galton-board/resource"
	"galton-board/systems"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/yohamta/donburi"
)

type Game struct {
	world     donburi.World
	config    *resource.SimConfig
	histogram *resource.Histogram
	eventBus  chan event.BallDroppedEvent
}

func NewGame() *Game {
	config := &resource.SimConfig{
		ScreenWidth:     800,
		ScreenHeight:    600,
		PinRows:         13,
		PinCols:         14, // Max cols = rows + 1
		PinSpacing:      80.0,
		BallRadius:      10.0,
		Gravity:         500.0,
		Restitution:     0.4,  // Slightly lower for less bounce from pins
		BallRestitution: 0.2,  // Much lower to prevent center explosion
		Damping:         0.98, // Energy loss over time (air resistance)
		SpawnNoise:      3.0,
	}

	world := donburi.NewWorld()

	// Setup Pins (Pyramid)
	for r := 0; r < config.PinRows; r++ {
		rowY := 100.0 + float64(r)*config.PinSpacing
		centerX := config.ScreenWidth / 2
		halfWidth := float64(r) * (config.PinSpacing / 2)

		for c := 0; c <= r; c++ {
			pinX := centerX - halfWidth + float64(c)*config.PinSpacing
			entity := world.Create(components.Pin, components.Position, components.Collider)
			entry := world.Entry(entity)
			components.Position.SetValue(entry, components.PositionData{Value: domain.Vector2{X: pinX, Y: rowY}})
			components.Collider.SetValue(entry, components.ColliderData{Radius: 3.0})
		}
	}

	return &Game{
		world:     world,
		config:    config,
		histogram: &resource.Histogram{Buckets: make([]int, config.PinRows+1)},
		eventBus:  make(chan event.BallDroppedEvent, 100),
	}
}

func (g *Game) Update() error {
	deltaTime := 1.0 / 60.0

	// Systems Sequence
	systems.SpawnSystem(g.world, g.config, deltaTime)
	systems.MoveSystem(g.world, g.config, deltaTime)
	systems.CollisionSystem(g.world, g.config)
	systems.BucketSystem(g.world, g.config, g.histogram, g.eventBus)

	// Event Handling (Side Effects)
	for len(g.eventBus) > 0 {
		ev := <-g.eventBus
		effects.SpawnFlash(g.world, g.config.ScreenWidth/2+float64(ev.BucketIndex-g.config.PinRows/2)*(g.config.ScreenWidth/float64(len(g.histogram.Buckets))), g.config.ScreenHeight-10)
		// Note: The X calculation here is rough, in a real impl it would match BucketSystem's logic exactly.
	}

	effects.UpdateFlashes(g.world, deltaTime)

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	systems.RenderSystem(screen, g.world, g.config, g.histogram)
	systems.RenderEffects(screen, g.world)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return int(g.config.ScreenWidth), int(g.config.ScreenHeight)
}

func main() {
	ebiten.SetWindowSize(800, 600)
	ebiten.SetWindowTitle("Galton Board Simulation")
	if err := ebiten.RunGame(NewGame()); err != nil {
		log.Fatal(err)
	}
}
