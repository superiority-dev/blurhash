package testimage

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"image"
	"strings"
	"testing"
)

// TestComparisonMatchesCases requires comparison.txt to be made from today's
// cases: the same fingerprint, count, and IDs and components in order.
func TestComparisonMatchesCases(t *testing.T) {
	file, err := Comparisons()
	if err != nil {
		t.Fatal(err)
	}

	if got, want := fingerprint(), file.value("fingerprint"); got != want {
		t.Fatalf("images have fingerprint %s, comparison.txt was made from %s, so it is out of date", got, want)
	}

	n := 0

	for _, c := range Cases() {
		for _, comp := range c.Components {
			if n >= len(file.Results) {
				t.Fatalf("comparison.txt ends at %d results", n)
			}

			if r := file.Results[n]; r.id != c.ID || r.components != comp {
				t.Fatalf("result %d is %s %v, want %s %v", n, r.id, r.components, c.ID, comp)
			}

			n++
		}
	}

	if n != len(file.Results) {
		t.Fatalf("comparison.txt has %d results, cases have %d", len(file.Results), n)
	}
}

// fingerprint returns the SHA-256 of every [Case.ID], component list and
// pixel.
func fingerprint() string {
	h := sha256.New()

	for _, c := range Cases() {
		fmt.Fprintf(h, "%s %v\n", c.ID, c.Components)

		for _, p := range rgba(c.Image()) {
			h.Write(p[:])
		}
	}

	return hex.EncodeToString(h.Sum(nil))
}

// rgba returns img's pixels in row order as 8-bit premultiplied RGBA.
func rgba(img image.Image) [][4]uint8 {
	b := img.Bounds()
	out := make([][4]uint8, 0, b.Dx()*b.Dy())

	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, a := img.At(x, y).RGBA()
			out = append(out, [4]uint8{uint8(r >> 8), uint8(g >> 8), uint8(bl >> 8), uint8(a >> 8)})
		}
	}

	return out
}

// value returns the rest of the header line starting with key, or "" if
// there is none.
func (c Comparison) value(key string) string {
	for _, line := range c.header {
		if v, ok := strings.CutPrefix(line, key+" "); ok {
			return v
		}
	}

	return ""
}
