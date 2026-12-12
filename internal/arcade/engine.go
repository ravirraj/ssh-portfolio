package arcade

import "math/rand/v2"

const (
	MaxFieldCols = 76
	MaxFieldRows = 26
	MinFieldCols = 32
	MinFieldRows = 10

	MaxProjectiles = 18
	MaxAsteroids   = 24
	MaxParticles   = 32
	MaxStars       = 28
	InitialHull    = 3
)

// GameState identifies the lifecycle phase of an Asteroid Field session.
type GameState uint8

const (
	StateReady GameState = iota
	StatePlaying
	StatePaused
	StateGameOver
)

// Engine holds deterministic, strictly bounded simulation state for one game.
type Engine struct {
	State       GameState
	Cols        int
	Rows        int
	Score       int
	HighScore   int
	Wave        int
	Cleared     int
	TickCount   int
	SpawnTimer  int
	Ship        Ship
	Projectiles []Projectile
	Asteroids   []Asteroid
	Particles   []Particle
	Stars       []Star

	rng *rand.Rand
}

// NewEngine constructs a deterministic Asteroid Field simulation.
func NewEngine(seed int64, cols, rows int) *Engine {
	src := rand.NewPCG(uint64(seed), uint64(seed)^0x9e3779b97f4a7c15)
	e := &Engine{
		State:       StateReady,
		Projectiles: make([]Projectile, 0, MaxProjectiles),
		Asteroids:   make([]Asteroid, 0, MaxAsteroids),
		Particles:   make([]Particle, 0, MaxParticles),
		Stars:       make([]Star, 0, MaxStars),
		rng:         rand.New(src),
	}
	e.SetDimensions(cols, rows)
	e.Reset(false)
	return e
}

func (e *Engine) pixelWidth() float64  { return float64(e.Cols * 2) }
func (e *Engine) pixelHeight() float64 { return float64(e.Rows * 4) }

// SetDimensions updates simulation bounds and clamps all existing entities safely.
func (e *Engine) SetDimensions(cols, rows int) {
	if cols < MinFieldCols {
		cols = MinFieldCols
	} else if cols > MaxFieldCols {
		cols = MaxFieldCols
	}
	if rows < MinFieldRows {
		rows = MinFieldRows
	} else if rows > MaxFieldRows {
		rows = MaxFieldRows
	}
	e.Cols = cols
	e.Rows = rows

	pw := e.pixelWidth()
	ph := e.pixelHeight()
	margin := 5.0
	if e.Ship.X < margin {
		e.Ship.X = pw / 2
	}
	if e.Ship.X > pw-margin {
		e.Ship.X = pw - margin
	}
	e.Ship.Y = ph - 6.0

	// Clamp asteroids & projectiles inside new bounds.
	for i := range e.Asteroids {
		if e.Asteroids[i].X < 2 {
			e.Asteroids[i].X = 2
		} else if e.Asteroids[i].X > pw-2 {
			e.Asteroids[i].X = pw - 2
		}
		if e.Asteroids[i].Y > ph-2 {
			e.Asteroids[i].Y = ph - 2
		}
	}
	for i := range e.Stars {
		if e.Stars[i].X >= pw {
			e.Stars[i].X = float64(int(e.Stars[i].X) % int(pw))
		}
		if e.Stars[i].Y >= ph {
			e.Stars[i].Y = float64(int(e.Stars[i].Y) % int(ph))
		}
	}
}

// Reset initializes a fresh game, preserving HighScore across restarts.
func (e *Engine) Reset(startPlaying bool) {
	if startPlaying {
		e.State = StatePlaying
	} else {
		e.State = StateReady
	}
	e.Score = 0
	e.Wave = 1
	e.Cleared = 0
	e.TickCount = 0
	e.SpawnTimer = 4
	e.Ship = Ship{
		X:      e.pixelWidth() / 2,
		Y:      e.pixelHeight() - 6.0,
		Radius: 3.2,
		Hull:   InitialHull,
	}
	e.Projectiles = e.Projectiles[:0]
	e.Asteroids = e.Asteroids[:0]
	e.Particles = e.Particles[:0]

	if len(e.Stars) == 0 {
		pw := e.pixelWidth()
		ph := e.pixelHeight()
		for i := 0; i < MaxStars; i++ {
			e.Stars = append(e.Stars, Star{
				X:     e.rng.Float64() * pw,
				Y:     e.rng.Float64() * ph,
				Speed: 0.25 + e.rng.Float64()*0.45,
			})
		}
	}
}

// MoveShip moves the spacecraft horizontally by dx cells (clamped inside playfield).
func (e *Engine) MoveShip(dir int) {
	if e.State != StatePlaying {
		return
	}
	step := 3.5 * float64(dir)
	margin := 5.0
	e.Ship.X += step
	if e.Ship.X < margin {
		e.Ship.X = margin
	}
	if maxX := e.pixelWidth() - margin; e.Ship.X > maxX {
		e.Ship.X = maxX
	}
}

// Fire spawns an upward energy projectile if cooldown and cap allow.
func (e *Engine) Fire() {
	if e.State != StatePlaying {
		return
	}
	if e.Ship.Cooldown > 0 || len(e.Projectiles) >= MaxProjectiles {
		return
	}
	e.Projectiles = append(e.Projectiles, Projectile{
		X:  e.Ship.X,
		Y:  e.Ship.Y - 4.0,
		VY: -3.2,
	})
	e.Ship.Cooldown = 2
}

// Step advances the simulation by one tick (only when StatePlaying).
func (e *Engine) Step() {
	if e.State != StatePlaying {
		return
	}
	e.TickCount++
	if e.Ship.Cooldown > 0 {
		e.Ship.Cooldown--
	}
	if e.Ship.InvulnTicks > 0 {
		e.Ship.InvulnTicks--
	}

	pw := e.pixelWidth()
	ph := e.pixelHeight()

	// Scroll background starfield.
	for i := range e.Stars {
		e.Stars[i].Y += e.Stars[i].Speed
		if e.Stars[i].Y >= ph {
			e.Stars[i].Y = 0
			e.Stars[i].X = e.rng.Float64() * pw
		}
	}

	// Update projectiles.
	keptProj := e.Projectiles[:0]
	for _, p := range e.Projectiles {
		p.Y += p.VY
		if p.Y >= 0 {
			keptProj = append(keptProj, p)
		}
	}
	e.Projectiles = keptProj

	// Update particles.
	keptPart := e.Particles[:0]
	for _, pt := range e.Particles {
		pt.X += pt.VX
		pt.Y += pt.VY
		pt.Life--
		if pt.Life > 0 {
			keptPart = append(keptPart, pt)
		}
	}
	e.Particles = keptPart

	// Spawn asteroids with wave-scaled cadence, bounded by MaxAsteroids.
	e.SpawnTimer--
	if e.SpawnTimer <= 0 {
		e.SpawnAsteroid()
		interval := 16 - e.Wave*2
		if interval < 6 {
			interval = 6
		}
		e.SpawnTimer = interval
	}

	// Update asteroids.
	keptAst := e.Asteroids[:0]
	for _, a := range e.Asteroids {
		a.X += a.VX
		a.Y += a.VY
		a.Angle += a.Spin
		if a.X < a.Radius {
			a.X = a.Radius
			a.VX = -a.VX
		} else if a.X > pw-a.Radius {
			a.X = pw - a.Radius
			a.VX = -a.VX
		}
		if a.Y-a.Radius <= ph+2 {
			keptAst = append(keptAst, a)
		}
	}
	e.Asteroids = keptAst

	e.resolveCollisions()
}

// SpawnAsteroid adds a bounded descending asteroid.
func (e *Engine) SpawnAsteroid() {
	if len(e.Asteroids) >= MaxAsteroids {
		return
	}
	sz := SizeSmall
	roll := e.rng.IntN(10)
	if roll >= 7 && e.Wave >= 2 {
		sz = SizeLarge
	} else if roll >= 4 {
		sz = SizeMedium
	}
	r := asteroidRadius(sz)
	pw := e.pixelWidth()
	x := r + e.rng.Float64()*(pw-2*r)
	baseSpeed := 0.55 + float64(e.Wave-1)*0.12 + e.rng.Float64()*0.35
	if baseSpeed > 1.8 {
		baseSpeed = 1.8
	}
	vx := (e.rng.Float64() - 0.5) * 0.45

	var shape [7]float64
	for i := range shape {
		shape[i] = 0.72 + e.rng.Float64()*0.38
	}

	e.Asteroids = append(e.Asteroids, Asteroid{
		X:      x,
		Y:      -r,
		VX:     vx,
		VY:     baseSpeed,
		Radius: r,
		Size:   sz,
		Shape:  shape,
		Angle:  e.rng.Float64() * 6.28,
		Spin:   (e.rng.Float64() - 0.5) * 0.14,
	})
}

func (e *Engine) resolveCollisions() {
	// 1. Projectiles vs Asteroids
	projAlive := make([]bool, len(e.Projectiles))
	for i := range projAlive {
		projAlive[i] = true
	}
	astAlive := make([]bool, len(e.Asteroids))
	for i := range astAlive {
		astAlive[i] = true
	}

	var fragments []Asteroid
	for pi, p := range e.Projectiles {
		if !projAlive[pi] {
			continue
		}
		for ai, a := range e.Asteroids {
			if !astAlive[ai] {
				continue
			}
			if circlesOverlap(p.X, p.Y, 1.4, a.X, a.Y, a.Radius) {
				projAlive[pi] = false
				astAlive[ai] = false
				e.Score += asteroidScore(a.Size)
				if e.Score > e.HighScore {
					e.HighScore = e.Score
				}
				e.Cleared++
				if e.Cleared%10 == 0 {
					e.Wave++
				}
				e.spawnExplosion(a.X, a.Y, 5)
				if a.Size == SizeLarge && len(e.Asteroids)+len(fragments)+2 <= MaxAsteroids {
					for _, dir := range []float64{-0.45, 0.45} {
						fragments = append(fragments, Asteroid{
							X:      a.X + dir*4,
							Y:      a.Y,
							VX:     dir,
							VY:     a.VY * 1.15,
							Radius: asteroidRadius(SizeSmall),
							Size:   SizeSmall,
							Shape:  a.Shape,
							Angle:  a.Angle,
							Spin:   a.Spin * 1.5,
						})
					}
				}
				break
			}
		}
	}

	// Compact projectiles & asteroids
	nextProj := e.Projectiles[:0]
	for i, p := range e.Projectiles {
		if projAlive[i] {
			nextProj = append(nextProj, p)
		}
	}
	e.Projectiles = nextProj

	nextAst := e.Asteroids[:0]
	for i, a := range e.Asteroids {
		if astAlive[i] {
			nextAst = append(nextAst, a)
		}
	}
	e.Asteroids = append(nextAst, fragments...)

	// 2. Ship vs Asteroids
	if e.Ship.InvulnTicks > 0 {
		return
	}
	for i, a := range e.Asteroids {
		if circlesOverlap(e.Ship.X, e.Ship.Y, e.Ship.Radius, a.X, a.Y, a.Radius*0.85) {
			e.Ship.Hull--
			e.Ship.InvulnTicks = 22
			e.spawnExplosion(e.Ship.X, e.Ship.Y, 7)
			// Remove collided asteroid
			e.Asteroids = append(e.Asteroids[:i], e.Asteroids[i+1:]...)
			if e.Ship.Hull <= 0 {
				e.Ship.Hull = 0
				e.State = StateGameOver
			}
			break
		}
	}
}

func (e *Engine) spawnExplosion(x, y float64, count int) {
	for i := 0; i < count && len(e.Particles) < MaxParticles; i++ {
		e.Particles = append(e.Particles, Particle{
			X:    x,
			Y:    y,
			VX:   (e.rng.Float64() - 0.5) * 2.4,
			VY:   (e.rng.Float64() - 0.5) * 2.4,
			Life: 5 + e.rng.IntN(5),
		})
	}
}
