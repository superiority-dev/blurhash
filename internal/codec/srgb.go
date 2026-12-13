package codec

import "math"

// cells divides [0, 1) for cellStart; no cell holds more than two
// thresholds.
const cells = 4096

// cellStart[k] is the byte of the linear value k/cells.
var cellStart = func() (table [cells]uint8) {
	q := 0

	for k := range table {
		for q < 255 && thresholds[q] <= float64(k)/cells {
			q++
		}

		table[k] = uint8(q)
	}

	return table
}()

// edges[q] and edges[q+1] are the thresholds below and above byte q, with
// -Inf below 0 and +Inf above 255.
var edges = func() (table [257]float64) {
	table[0], table[256] = math.Inf(-1), math.Inf(1)
	copy(table[1:256], thresholds[:])

	return table
}()

// toSRGB returns the byte of linear value v: the number of thresholds v
// reaches, which rounds the inverse curve half up. It looks up v's cell, then
// steps to the exact byte against the thresholds.
func toSRGB(v float64) int {
	switch {
	case math.IsNaN(v):
		return 255
	case v <= 0:
		return 0
	case v >= 1:
		return 255
	}

	q := int(cellStart[int(v*cells)])

	for v < edges[q] {
		q--
	}

	for v >= edges[q+1] {
		q++
	}

	return q
}
