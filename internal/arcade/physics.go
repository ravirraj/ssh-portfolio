package arcade

import "math"

// AsteroidSize categorizes asteroid radii, HP, and score values.
type AsteroidSize uint8

const (
	SizeSmall AsteroidSize = iota
	SizeMedium
	SizeLarge
)

// Point represents a 2D offset vertex in pixel coordinates.
type Point struct {
	X, Y float64
}

// Ship represents the player's spacecraft.
type Ship struct {
	X           float64
	Y           float64
	Radius      float64
	Hull        int
	InvulnTicks int
	Cooldown    int
}

// Projectile represents an upward-moving energy bolt.
type Projectile struct {
	X, Y float64
	VY   float64
}

// Asteroid represents a descending irregular rock.
type Asteroid struct {
	X, Y   float64
	VX, VY float64
	Radius float64
	Size   AsteroidSize
	Shape  [7]float64 // radial multipliers for irregular 7-gon outline
	Angle  float64
	Spin   float64
}

// Particle represents a short-lived explosion/hit spark.
type Particle struct {
	X, Y   float64
	VX, VY float64
	Life   int
}

// Star represents a subtle background star.
type Star struct {
	X, Y  float64
	Speed float64
}

func circlesOverlap(x1, y1, r1, x2, y2, r2 float64) bool {
	dx := x1 - x2
	dy := y1 - y2
	rSum := r1 + r2
	return dx*dx+dy*dy <= rSum*rSum
}

func asteroidScore(sz AsteroidSize) int {
	switch sz {
	case SizeLarge:
		return 100
	case SizeMedium:
		return 60
	default:
		return 30
	}
}

func asteroidRadius(sz AsteroidSize) float64 {
	switch sz {
	case SizeLarge:
		return 6.5
	case SizeMedium:
		return 4.2
	default:
		return 2.6
	}
}

func asteroidVertices(a Asteroid) [7][2]int {
	var pts [7][2]int
	const step = (2 * math.Pi) / 7.0
	for i := 0; i < 7; i++ {
		ang := a.Angle + float64(i)*step
		r := a.Radius * a.Shape[i]
		pts[i][0] = int(math.Round(a.X + math.Cos(ang)*r))
		pts[i][1] = int(math.Round(a.Y + math.Sin(ang)*r))
	}
	return pts
}
