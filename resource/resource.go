package resource

type SimConfig struct {
	ScreenWidth     float64
	ScreenHeight    float64
	PinRows         int
	PinCols         int
	PinSpacing      float64
	BallRadius      float64
	Gravity         float64
	Restitution     float64 // For pin collision
	BallRestitution float64 // For ball-ball collision
	Damping         float64 // Velocity decay factor (e.g., 0.99)
	SpawnNoise      float64
}

type Histogram struct {
	Buckets []int
}
