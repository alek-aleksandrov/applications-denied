package game

import "testing"

func TestSpecForEffects(t *testing.T) {
	if s := SpecFor(FoodApplication); s.Grow != 1 || s.Score != 10 {
		t.Errorf("application spec = %+v", s)
	}
	if s := SpecFor(FoodRejection); s.Grow != 1 || s.Score != 5 || s.SpeedMult >= 1 || s.SpeedTicks == 0 {
		t.Errorf("rejection spec = %+v (want grow, small score, speed-up)", s)
	}
	if s := SpecFor(FoodGhost); s.Grow != 1 || s.Score != 25 {
		t.Errorf("ghost spec = %+v", s)
	}
	if s := SpecFor(FoodTakehome); s.Grow != 0 || s.SpeedMult <= 1 || s.SpeedTicks == 0 {
		t.Errorf("takehome spec = %+v (want no grow, slow-down)", s)
	}
	if s := SpecFor(FoodSpam); !s.ShrinkOnEat || s.Score != -5 {
		t.Errorf("spam spec = %+v (want shrink, negative score)", s)
	}
}

func TestFoodTypeName(t *testing.T) {
	want := map[FoodType]string{
		FoodApplication: "application", FoodRejection: "rejection",
		FoodGhost: "ghost", FoodTakehome: "takehome", FoodSpam: "spam",
	}
	for ft, name := range want {
		if got := ft.Name(); got != name {
			t.Errorf("Name(%d) = %q, want %q", ft, got, name)
		}
	}
}

func TestSpawnFoodLandsOnFreeCell(t *testing.T) {
	s := NewSpawner(1)
	occupied := []Point{}
	for y := 0; y < 20; y++ {
		for x := 0; x < 20; x++ {
			if !(x == 5 && y == 5) { // leave exactly one free cell
				occupied = append(occupied, Point{x, y})
			}
		}
	}
	f, ok := s.SpawnFood(occupied, 20, 20, 0)
	if !ok {
		t.Fatal("expected a spawn when one cell is free")
	}
	if f.Pos != (Point{5, 5}) {
		t.Errorf("spawn pos = %v, want the only free cell {5,5}", f.Pos)
	}
}

func TestSpawnFoodFailsWhenFull(t *testing.T) {
	s := NewSpawner(1)
	var occupied []Point
	for y := 0; y < 20; y++ {
		for x := 0; x < 20; x++ {
			occupied = append(occupied, Point{x, y})
		}
	}
	if _, ok := s.SpawnFood(occupied, 20, 20, 0); ok {
		t.Error("expected no spawn when board is full")
	}
}

func TestSpawnGhostHasExpiry(t *testing.T) {
	s := NewSpawner(1)
	// Spawn until we get a ghost, then check its expiry is set relative to tick.
	for i := 0; i < 2000; i++ {
		f, _ := s.SpawnFood(nil, 20, 20, 100)
		if f.Type == FoodGhost {
			if f.ExpiresAtTick <= 100 {
				t.Errorf("ghost ExpiresAtTick = %d, want > 100", f.ExpiresAtTick)
			}
			return
		}
	}
	t.Skip("no ghost spawned in sample (unlikely)")
}

func TestSpawnDeterministicWithSeed(t *testing.T) {
	a := NewSpawner(42)
	b := NewSpawner(42)
	for i := 0; i < 10; i++ {
		fa, _ := a.SpawnFood(nil, 20, 20, 0)
		fb, _ := b.SpawnFood(nil, 20, 20, 0)
		if fa.Type != fb.Type || fa.Pos != fb.Pos {
			t.Fatalf("seeded spawners diverged at %d: %+v vs %+v", i, fa, fb)
		}
	}
}
