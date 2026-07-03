package game

import "math/rand"

// FoodType enumerates the edible items on the board.
type FoodType int

const (
	FoodApplication FoodType = iota // 📄 grow, points
	FoodRejection                   // 📧 grow, points, speeds you up
	FoodGhost                       // 👻 timed bonus, disappears
	FoodTakehome                    // 📚 slows you down
	FoodSpam                        // 📨 shrinks you, negative points
)

// Name returns the lowercase identifier used as the toast "kind".
func (t FoodType) Name() string {
	switch t {
	case FoodApplication:
		return "application"
	case FoodRejection:
		return "rejection"
	case FoodGhost:
		return "ghost"
	case FoodTakehome:
		return "takehome"
	default:
		return "spam"
	}
}

// Food is a single item placed on the grid.
type Food struct {
	Type          FoodType
	Pos           Point
	Company       string
	ExpiresAtTick int // >0 means it vanishes at this tick (ghosting); 0 = permanent
}

// FoodSpec is the gameplay effect of eating a food type.
type FoodSpec struct {
	Grow        int     // segments added (0 or 1)
	ShrinkOnEat bool    // remove a tail segment on eat
	Score       int     // points added (may be negative)
	SpeedMult   float64 // temporary tick-interval multiplier (<1 faster, >1 slower); 1 = none
	SpeedTicks  int     // duration of the speed effect in ticks
}

const ghostLifetimeTicks = 30

// SpecFor returns the effect spec for a food type.
func SpecFor(t FoodType) FoodSpec {
	switch t {
	case FoodApplication:
		return FoodSpec{Grow: 1, Score: 10, SpeedMult: 1}
	case FoodRejection:
		return FoodSpec{Grow: 1, Score: 5, SpeedMult: 0.7, SpeedTicks: 24}
	case FoodGhost:
		return FoodSpec{Grow: 1, Score: 25, SpeedMult: 1}
	case FoodTakehome:
		return FoodSpec{Grow: 0, Score: 0, SpeedMult: 1.6, SpeedTicks: 20}
	default: // FoodSpam
		return FoodSpec{Grow: 0, ShrinkOnEat: true, Score: -5, SpeedMult: 1}
	}
}

// Companies is the fixed list of parody employers used in toast flavor text.
var Companies = []string{
	"Initech", "Globex", "Hooli", "Vandelay Industries", "Pied Piper",
	"Wayne Enterprises", "Wonka Industries", "Stark Industries", "Cyberdyne",
	"Umbrella Corp", "Soylent Corp", "Aperture Science",
}

// weighted spawn table: higher weight = more common.
var spawnWeights = []struct {
	Type   FoodType
	Weight int
}{
	{FoodApplication, 60},
	{FoodRejection, 14},
	{FoodTakehome, 10},
	{FoodGhost, 8},
	{FoodSpam, 8},
}

// Spawner produces food at random free cells with a deterministic RNG.
type Spawner struct {
	rng *rand.Rand
}

// NewSpawner returns a Spawner seeded for reproducible sequences.
func NewSpawner(seed int64) *Spawner {
	return &Spawner{rng: rand.New(rand.NewSource(seed))}
}

func (s *Spawner) pickType() FoodType {
	total := 0
	for _, w := range spawnWeights {
		total += w.Weight
	}
	n := s.rng.Intn(total)
	for _, w := range spawnWeights {
		if n < w.Weight {
			return w.Type
		}
		n -= w.Weight
	}
	return FoodApplication
}

// SpawnFood places a weighted-random food on a random free cell of a w×h grid.
// occupied lists cells that are unavailable (snake + existing food). It returns
// ok=false when there are no free cells. tick is the current game tick, used to
// set ghost expiry.
func (s *Spawner) SpawnFood(occupied []Point, w, h, tick int) (Food, bool) {
	taken := make(map[Point]bool, len(occupied))
	for _, p := range occupied {
		taken[p] = true
	}
	free := make([]Point, 0, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			p := Point{x, y}
			if !taken[p] {
				free = append(free, p)
			}
		}
	}
	if len(free) == 0 {
		return Food{}, false
	}
	ft := s.pickType()
	f := Food{
		Type:    ft,
		Pos:     free[s.rng.Intn(len(free))],
		Company: Companies[s.rng.Intn(len(Companies))],
	}
	if ft == FoodGhost {
		f.ExpiresAtTick = tick + ghostLifetimeTicks
	}
	return f, true
}
