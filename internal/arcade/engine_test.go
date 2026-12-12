package arcade

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestEngineMovementBoundsAndFire(t *testing.T) {
	e := NewEngine(42, 40, 14)
	e.Reset(true)

	// Move far left and verify clamped inside playfield.
	for i := 0; i < 40; i++ {
		e.MoveShip(-1)
	}
	if e.Ship.X < 5.0 {
		t.Fatalf("ship moved past left boundary: %v", e.Ship.X)
	}

	// Move far right and verify clamped inside playfield.
	for i := 0; i < 80; i++ {
		e.MoveShip(1)
	}
	if e.Ship.X > e.pixelWidth()-5.0 {
		t.Fatalf("ship moved past right boundary: %v", e.Ship.X)
	}

	// Fire respects cooldown and MaxProjectiles.
	e.Fire()
	if len(e.Projectiles) != 1 {
		t.Fatalf("expected 1 projectile, got %d", len(e.Projectiles))
	}
	e.Fire() // cooldown active
	if len(e.Projectiles) != 1 {
		t.Fatalf("expected cooldown to block second immediate fire, got %d", len(e.Projectiles))
	}
}

func TestEngineCollisionScoreWaveHullAndGameOver(t *testing.T) {
	e := NewEngine(7, 40, 14)
	e.Reset(true)

	// Place a large asteroid directly above a projectile -> score +100 and 2 small fragments.
	e.Asteroids = append(e.Asteroids, Asteroid{
		X: 40, Y: 20, VY: 0.5, Radius: asteroidRadius(SizeLarge), Size: SizeLarge,
	})
	e.Projectiles = append(e.Projectiles, Projectile{X: 40, Y: 20, VY: -3})
	e.Cleared = 9 // 10th clear triggers wave 2
	e.resolveCollisions()

	if e.Score != 100 || e.HighScore != 100 {
		t.Fatalf("expected Score=100 HighScore=100, got %d/%d", e.Score, e.HighScore)
	}
	if e.Wave != 2 {
		t.Fatalf("expected Wave=2 after 10 clears, got %d", e.Wave)
	}
	if len(e.Asteroids) != 2 {
		t.Fatalf("expected 2 split fragments, got %d", len(e.Asteroids))
	}

	// 3 ship collisions reduce Hull from 3 -> 0 and transition to StateGameOver.
	for hit := 0; hit < 3; hit++ {
		e.Ship.InvulnTicks = 0
		e.Asteroids = append(e.Asteroids, Asteroid{
			X: e.Ship.X, Y: e.Ship.Y, Radius: asteroidRadius(SizeSmall), Size: SizeSmall,
		})
		e.resolveCollisions()
	}
	if e.Ship.Hull != 0 || e.State != StateGameOver {
		t.Fatalf("expected Hull=0 StateGameOver, got hull=%d state=%v", e.Ship.Hull, e.State)
	}

	// Restart preserves HighScore.
	e.Reset(true)
	if e.Score != 0 || e.HighScore != 100 || e.Ship.Hull != InitialHull || e.State != StatePlaying {
		t.Fatalf("unexpected restart state: score=%d best=%d hull=%d state=%v", e.Score, e.HighScore, e.Ship.Hull, e.State)
	}
}

func TestEngineBoundedEntitiesAndNoTicksOutsidePlaying(t *testing.T) {
	e := NewEngine(99, 50, 18)
	e.Reset(true)
	for i := 0; i < 2000; i++ {
		if i%3 == 0 {
			e.Fire()
		}
		e.Step()
		if len(e.Asteroids) > MaxAsteroids {
			t.Fatalf("asteroids exceeded cap: %d", len(e.Asteroids))
		}
		if len(e.Projectiles) > MaxProjectiles {
			t.Fatalf("projectiles exceeded cap: %d", len(e.Projectiles))
		}
		if len(e.Particles) > MaxParticles {
			t.Fatalf("particles exceeded cap: %d", len(e.Particles))
		}
		if len(e.Stars) > MaxStars {
			t.Fatalf("stars exceeded cap: %d", len(e.Stars))
		}
		if e.State == StateGameOver {
			e.Reset(true)
		}
	}

	// Resize clamps safely.
	e.SetDimensions(MinFieldCols, MinFieldRows)
	if e.Ship.X > e.pixelWidth() {
		t.Fatalf("ship outside resized field: %v > %v", e.Ship.X, e.pixelWidth())
	}

	// No active ticks on Ready, Paused, GameOver, or small terminal.
	m := NewModel(1, 100, 30, 15)
	if cmd := m.scheduleTick(); cmd != nil {
		t.Fatal("expected nil tick cmd in StateReady")
	}
	m, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeySpace})
	if m.Engine.State != StatePlaying || cmd == nil {
		t.Fatal("expected StatePlaying and tick cmd after Space")
	}
	m, _ = m.Update(tea.KeyPressMsg{Code: 'p', Text: "p"})
	if m.Engine.State != StatePaused || m.scheduleTick() != nil {
		t.Fatal("expected StatePaused and nil tick cmd after 'p'")
	}
	// Stale tickMsg ignored when paused.
	prevTicks := m.Engine.TickCount
	m, tickCmd := m.Update(tickMsg{seq: m.tickSeq - 1})
	if m.Engine.TickCount != prevTicks || tickCmd != nil {
		t.Fatal("stale tickMsg mutated paused engine")
	}
}

func TestLimiterCapAndIdempotentRelease(t *testing.T) {
	lim := NewLimiter(3)
	g1 := NewSessionGuard(lim)
	g2 := NewSessionGuard(lim)
	g3 := NewSessionGuard(lim)
	g4 := NewSessionGuard(lim)

	if !g1.Acquire() || !g2.Acquire() || !g3.Acquire() {
		t.Fatal("expected first 3 acquires to succeed")
	}
	if g4.Acquire() {
		t.Fatal("expected 4th acquire to be rejected at 3/3")
	}
	if lim.Active() != 3 {
		t.Fatalf("expected Active()==3, got %d", lim.Active())
	}

	// Double release does not underflow.
	g1.Release()
	g1.Release()
	if lim.Active() != 2 {
		t.Fatalf("expected Active()==2 after g1 release, got %d", lim.Active())
	}
	if !g4.Acquire() {
		t.Fatal("expected g4 acquire to succeed after slot freed")
	}
	g2.Release()
	g3.Release()
	g4.Release()
	if lim.Active() != 0 {
		t.Fatalf("expected Active()==0, got %d", lim.Active())
	}
}
