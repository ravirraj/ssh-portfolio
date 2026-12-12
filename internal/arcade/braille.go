package arcade

// Layer constants prioritize foreground elements over background stars.
const (
	LayerNone uint8 = iota
	LayerStar
	LayerAsteroid
	LayerParticle
	LayerProjectile
	LayerShip
)

// brailleBit maps (dx in [0,1], dy in [0,3]) to Unicode Braille dot bitmasks.
var brailleBit = [2][4]uint8{
	{0x01, 0x02, 0x04, 0x40},
	{0x08, 0x10, 0x20, 0x80},
}

// Canvas renders 2x4 dot-matrix shapes into Unicode Braille cells (or ASCII fallback)
// using preallocated buffers to avoid per-frame slice allocations.
type Canvas struct {
	cols   int
	rows   int
	dots   []uint8
	layers []uint8
}

// NewCanvas allocates a Braille canvas of cols x rows terminal cells.
func NewCanvas(cols, rows int) *Canvas {
	c := &Canvas{}
	c.Resize(cols, rows)
	return c
}

// Resize adjusts the canvas dimensions, reusing backing slices when large enough.
func (c *Canvas) Resize(cols, rows int) {
	if cols < 1 {
		cols = 1
	}
	if rows < 1 {
		rows = 1
	}
	c.cols = cols
	c.rows = rows
	n := cols * rows
	if cap(c.dots) < n {
		c.dots = make([]uint8, n)
		c.layers = make([]uint8, n)
	} else {
		c.dots = c.dots[:n]
		c.layers = c.layers[:n]
	}
	c.Clear()
}

// Clear resets all dots and layers to zero without allocating.
func (c *Canvas) Clear() {
	clear(c.dots)
	clear(c.layers)
}

// PixelWidth returns horizontal resolution in Braille dots.
func (c *Canvas) PixelWidth() int { return c.cols * 2 }

// PixelHeight returns vertical resolution in Braille dots.
func (c *Canvas) PixelHeight() int { return c.rows * 4 }

// Set turns on a dot at pixel coordinates (px, py) with priority layer.
func (c *Canvas) Set(px, py int, layer uint8) {
	if px < 0 || py < 0 || px >= c.cols*2 || py >= c.rows*4 {
		return
	}
	cx := px >> 1
	cy := py >> 2
	idx := cy*c.cols + cx
	c.dots[idx] |= brailleBit[px&1][py&3]
	if layer > c.layers[idx] {
		c.layers[idx] = layer
	}
}

// DrawLine draws a Bresenham line between (x0,y0) and (x1,y1).
func (c *Canvas) DrawLine(x0, y0, x1, y1 int, layer uint8) {
	dx := x1 - x0
	if dx < 0 {
		dx = -dx
	}
	dy := y1 - y0
	if dy < 0 {
		dy = -dy
	}
	sx := -1
	if x0 < x1 {
		sx = 1
	}
	sy := -1
	if y0 < y1 {
		sy = 1
	}
	err := dx - dy
	for {
		c.Set(x0, y0, layer)
		if x0 == x1 && y0 == y1 {
			break
		}
		e2 := 2 * err
		if e2 > -dy {
			err -= dy
			x0 += sx
		}
		if e2 < dx {
			err += dx
			y0 += sy
		}
	}
}

// Cell returns the Unicode Braille rune (or ASCII fallback rune) and highest layer at (cx, cy).
func (c *Canvas) Cell(cx, cy int, asciiFallback bool) (rune, uint8) {
	idx := cy*c.cols + cx
	mask := c.dots[idx]
	layer := c.layers[idx]
	if mask == 0 {
		return ' ', LayerNone
	}
	if asciiFallback {
		switch layer {
		case LayerShip:
			return '^', layer
		case LayerProjectile:
			return '|', layer
		case LayerAsteroid:
			return 'O', layer
		case LayerParticle:
			return '*', layer
		default:
			return '.', layer
		}
	}
	return rune(0x2800) + rune(mask), layer
}
