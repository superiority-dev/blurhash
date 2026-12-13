package codec

import (
	"math"
	"testing"
)

// TestCacheGet requires get to return cosine's values bit for bit and to
// reuse a table it has cached, and the cache to stay within maxCachedSides
// and cacheFloats with a true float count, over sizes that evict tables and
// pass the budget.
func TestCacheGet(t *testing.T) {
	var c cache

	// Tiny and odd sizes; 32 again while it is cached; more sizes than
	// maxCachedSides, so tables are evicted, 24 among them before it returns;
	// and 2000, whose 9 rows are over cacheFloats.
	for _, side := range []int{1, 2, 3, 32, 24, 32, 21, 18, 100, 7, 9, 11, 13, 32, 2000, 24} {
		for _, count := range []int{1, 4, 9} {
			var cached [][]float64
			for _, tb := range c.tables {
				if tb.side == side {
					cached = tb.cos
				}
			}

			cos := c.get(side, count)

			if cached != nil && &cos[0][0] != &cached[0][0] {
				t.Fatalf("side %d: the cached table was rebuilt", side)
			}

			for k := range count {
				for p := range side/2 + 1 {
					got, want := cos[k][p], cosine(k, p, side)
					if math.Float64bits(got) != math.Float64bits(want) {
						t.Fatalf("side %d: table[%d][%d] = %v, cosine gives %v", side, k, p, got, want)
					}
				}
			}

			if len(c.tables) > maxCachedSides || c.floats > cacheFloats {
				t.Fatalf("side %d: %d tables, %d floats", side, len(c.tables), c.floats)
			}

			floats := 0
			for _, tb := range c.tables {
				floats += tb.floats()
			}

			if floats != c.floats {
				t.Fatalf("side %d: counted %d floats, cache says %d", side, floats, c.floats)
			}
		}
	}

	if c.tables[0].side != 24 {
		t.Errorf("most recent table has side %d, want 24", c.tables[0].side)
	}

	for _, tb := range c.tables {
		if tb.side == 2000 {
			t.Errorf("a table of %d floats is cached, over the budget of %d", tb.floats(), cacheFloats)
		}
	}
}
