package domain

import (
	"testing"
)

func TestCheckCollision(t *testing.T) {
	tests := []struct {
		name     string
		p1, p2   Vector2
		r1, r2   float64
		wantColl bool
	}{
		{"Collide", Vector2{0, 0}, Vector2{1, 0}, 1.0, 1.0, true},
		{"JustTouch", Vector2{0, 0}, Vector2{2, 0}, 1.0, 1.0, false}, // Specification says dist < r1+r2
		{"Far", Vector2{0, 0}, Vector2{5, 0}, 1.0, 1.0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, _ := CheckCollision(tt.p1, tt.p2, tt.r1, tt.r2)
			if got != tt.wantColl {
				t.Errorf("CheckCollision() = %v, want %v", got, tt.wantColl)
			}
		})
	}
}

func TestResolveCollision(t *testing.T) {
	// Normal is pointing from pin to ball
	normal := Vector2{0, 1} // Ball hitting a pin from above (pin is below ball) - wait, normally pin is static.
	// If normal is {0, 1}, the surface is horizontal.
	velocity := Vector2{0, -1} // Moving down
	restitution := 0.5

	vNew := ResolveCollision(velocity, normal, restitution)

	// V_new = (0, -1) - (1 + 0.5)((0, -1).(0, 1))(0, 1)
	// dot = -1
	// impulse = (0, 1) * (-(1.5)*-1) = (0, 1) * 1.5 = (0, 1.5)
	// vNew = (0, -1) + (0, 1.5) = (0, 0.5)

	// Since we add noise to X, we only check Y
	if vNew.Y <= 0 {
		t.Errorf("ResolveCollision() Y velocity should be positive, got %v", vNew.Y)
	}

	// Check moving away case
	velocityAway := Vector2{0, 1}
	vNewAway := ResolveCollision(velocityAway, normal, restitution)
	if vNewAway != velocityAway {
		t.Errorf("ResolveCollision() should not change velocity if moving away, got %v", vNewAway)
	}
}
