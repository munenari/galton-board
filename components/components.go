package components

import (
	"galton-board/domain"
	"github.com/yohamta/donburi"
)

type BallData struct {
	Tag bool // Simplified tag as a component
}

var Ball = donburi.NewComponentType[BallData]()

type PinData struct {
	Tag bool
}

var Pin = donburi.NewComponentType[PinData]()

type PositionData struct {
	Value domain.Vector2
}

var Position = donburi.NewComponentType[PositionData]()

type VelocityData struct {
	Value domain.Vector2
}

var Velocity = donburi.NewComponentType[VelocityData]()

type ColliderData struct {
	Radius float64
}

var Collider = donburi.NewComponentType[ColliderData]()
