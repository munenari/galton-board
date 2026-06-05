package domain

import (
	"math"
	"math/rand"
)

type Vector2 struct {
	X, Y float64
}

func (v Vector2) Add(other Vector2) Vector2 {
	return Vector2{v.X + other.X, v.Y + other.Y}
}

func (v Vector2) Sub(other Vector2) Vector2 {
	return Vector2{v.X - other.X, v.Y - other.Y}
}

func (v Vector2) Mul(scalar float64) Vector2 {
	return Vector2{v.X * scalar, v.Y * scalar}
}

func (v Vector2) Dot(other Vector2) float64 {
	return v.X*other.X + v.Y*other.Y
}

func (v Vector2) Length() float64 {
	return math.Sqrt(v.X*v.X + v.Y*v.Y)
}

func (v Vector2) Normalize() Vector2 {
	l := v.Length()
	if l == 0 {
		return Vector2{0, 0}
	}
	return v.Mul(1.0 / l)
}

// CheckCollision checks if two circles collide.
func CheckCollision(p1, p2 Vector2, r1, r2 float64) (bool, Vector2) {
	distVec := p1.Sub(p2)
	dist := distVec.Length()
	if dist < r1+r2 {
		return true, distVec.Normalize()
	}
	return false, Vector2{}
}

// ResolveCollision calculates the new velocity after a collision with a static object.
func ResolveCollision(velocity Vector2, normal Vector2, restitution float64) Vector2 {
	// V_new = V - (1 + e)(V . N)N
	dot := velocity.Dot(normal)
	if dot > 0 {
		return velocity // Moving away from the collision surface
	}

	impulse := normal.Mul(-(1 + restitution) * dot)
	vNew := velocity.Add(impulse)

	// Add chaos noise to prevent perfect stacking/centering
	noiseX := (rand.Float64()*2 - 1) * 0.05
	vNew.X += noiseX

	return vNew
}
