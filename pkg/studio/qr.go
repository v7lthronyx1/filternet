package studio

import "fmt"

type qrSpec struct{ ec, b1, d1, b2, d2 int }

var qrSpecs = [21]qrSpec{
	{}, {7, 1, 19, 0, 0}, {10, 1, 34, 0, 0}, {15, 1, 55, 0, 0}, {20, 1, 80, 0, 0}, {26, 1, 108, 0, 0},
	{18, 2, 68, 0, 0}, {20, 2, 78, 0, 0}, {24, 2, 97, 0, 0}, {30, 2, 116, 0, 0}, {18, 2, 68, 2, 69},
	{20, 4, 81, 0, 0}, {24, 2, 92, 2, 93}, {26, 4, 107, 0, 0}, {30, 3, 115, 1, 116}, {22, 5, 87, 1, 88},
	{24, 5, 98, 1, 99}, {28, 1, 107, 5, 108}, {30, 5, 120, 1, 121}, {28, 3, 113, 4, 114}, {28, 3, 107, 5, 108},
}

var qrAlign = [21][]int{
	{}, {}, {6, 18}, {6, 22}, {6, 26}, {6, 30}, {6, 34}, {6, 22, 38}, {6, 24, 42}, {6, 26, 46}, {6, 28, 50},
	{6, 30, 54}, {6, 32, 58}, {6, 34, 62}, {6, 26, 46, 66}, {6, 26, 48, 70}, {6, 26, 50, 74}, {6, 30, 54, 78},
	{6, 30, 56, 82}, {6, 30, 58, 86}, {6, 34, 62, 90},
}

var qrExp, qrLog = func() (exp [512]int, log [256]int) {
	x := 1
	for i := 0; i < 255; i++ {
		exp[i], log[x] = x, i
		x <<= 1
		if x&0x100 != 0 {
			x ^= 0x11D
		}
	}
	for i := 255; i < 512; i++ {
		exp[i] = exp[i-255]
	}
	return
}()

func qrMul(a, b int) int {
	if a == 0 || b == 0 {
		return 0
	}
	return qrExp[qrLog[a]+qrLog[b]]
}

func qrReedSolomon(data []int, n int) []int {
	gen := []int{1}
	for i := 0; i < n; i++ {
		next := make([]int, len(gen)+1)
		for j, a := range gen {
			next[j] ^= a
			next[j+1] ^= qrMul(a, qrExp[i])
		}
		gen = next
	}
	res := append(append([]int{}, data...), make([]int, n)...)
	for i := range data {
		if c := res[i]; c != 0 {
			for j := 1; j < len(gen); j++ {
				res[i+j] ^= qrMul(gen[j], c)
			}
		}
	}
	return res[len(data):]
}

func qrCodewordBits(payload []byte, ver int) []int {
	s := qrSpecs[ver]
	capBytes := s.b1*s.d1 + s.b2*s.d2
	var bits []int
	put := func(v, n int) {
		for i := n - 1; i >= 0; i-- {
			bits = append(bits, v>>i&1)
		}
	}
	put(4, 4)
	if ver <= 9 {
		put(len(payload), 8)
	} else {
		put(len(payload), 16)
	}
	for _, b := range payload {
		put(int(b), 8)
	}
	if t := capBytes*8 - len(bits); t < 4 {
		put(0, t)
	} else {
		put(0, 4)
	}
	for len(bits)%8 != 0 {
		bits = append(bits, 0)
	}
	var cw []int
	for i := 0; i < len(bits); i += 8 {
		v := 0
		for _, b := range bits[i : i+8] {
			v = v<<1 | b
		}
		cw = append(cw, v)
	}
	for i := 0; len(cw) < capBytes; i++ {
		cw = append(cw, [2]int{0xEC, 0x11}[i%2])
	}
	var blocks, ecs [][]int
	pos := 0
	for _, g := range [][2]int{{s.b1, s.d1}, {s.b2, s.d2}} {
		for i := 0; i < g[0]; i++ {
			blk := cw[pos : pos+g[1]]
			pos += g[1]
			blocks = append(blocks, blk)
			ecs = append(ecs, qrReedSolomon(blk, s.ec))
		}
	}
	bits = bits[:0:0]
	for i := 0; i < s.d1+1; i++ {
		for _, blk := range blocks {
			if i < len(blk) {
				put(blk[i], 8)
			}
		}
	}
	for i := 0; i < s.ec; i++ {
		for _, e := range ecs {
			put(e[i], 8)
		}
	}
	return bits
}

type qrGrid struct {
	size     int
	mod, fix [][]bool
}

func (g *qrGrid) set(r, c int, v bool) {
	if r >= 0 && c >= 0 && r < g.size && c < g.size {
		g.mod[r][c], g.fix[r][c] = v, true
	}
}

func qrAbs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func newQRGrid(ver int) *qrGrid {
	n := 17 + 4*ver
	g := &qrGrid{size: n, mod: make([][]bool, n), fix: make([][]bool, n)}
	for i := range g.mod {
		g.mod[i], g.fix[i] = make([]bool, n), make([]bool, n)
	}
	for _, o := range [][2]int{{3, 3}, {3, n - 4}, {n - 4, 3}} {
		for dr := -4; dr <= 4; dr++ {
			for dc := -4; dc <= 4; dc++ {
				d := max(qrAbs(dr), qrAbs(dc))
				g.set(o[0]+dr, o[1]+dc, d != 2 && d != 4)
			}
		}
	}
	for _, r := range qrAlign[ver] {
		for _, c := range qrAlign[ver] {
			if g.fix[r][c] {
				continue
			}
			for dr := -2; dr <= 2; dr++ {
				for dc := -2; dc <= 2; dc++ {
					g.set(r+dr, c+dc, max(qrAbs(dr), qrAbs(dc)) != 1)
				}
			}
		}
	}
	for i := 8; i < n-8; i++ {
		if !g.fix[6][i] {
			g.set(6, i, i%2 == 0)
		}
		if !g.fix[i][6] {
			g.set(i, 6, i%2 == 0)
		}
	}
	for i := 0; i < 9; i++ {
		if !g.fix[8][i] {
			g.set(8, i, false)
		}
		if !g.fix[i][8] {
			g.set(i, 8, false)
		}
		if i < 8 {
			g.set(8, n-1-i, false)
			g.set(n-1-i, 8, false)
		}
	}
	g.set(n-8, 8, true)
	if ver >= 7 {
		d := ver << 12
		for i := 17; i > 11; i-- {
			if d>>i&1 != 0 {
				d ^= 0x1F25 << (i - 12)
			}
		}
		v := ver<<12 | d
		for i := 0; i < 18; i++ {
			b := v>>i&1 != 0
			g.set(i/3, n-11+i%3, b)
			g.set(n-11+i%3, i/3, b)
		}
	}
	return g
}

var qrMasks = [8]func(r, c int) bool{
	func(r, c int) bool { return (r+c)%2 == 0 },
	func(r, c int) bool { return r%2 == 0 },
	func(r, c int) bool { return c%3 == 0 },
	func(r, c int) bool { return (r+c)%3 == 0 },
	func(r, c int) bool { return (r/2+c/3)%2 == 0 },
	func(r, c int) bool { return r*c%2+r*c%3 == 0 },
	func(r, c int) bool { return (r*c%2+r*c%3)%2 == 0 },
	func(r, c int) bool { return ((r+c)%2+r*c%3)%2 == 0 },
}

func (g *qrGrid) masked(bits []int, mask int) [][]bool {
	n := g.size
	m := make([][]bool, n)
	for i := range m {
		m[i] = append([]bool{}, g.mod[i]...)
	}
	bi, up := 0, true
	for c := n - 1; c > 0; c -= 2 {
		if c == 6 {
			c--
		}
		for i := 0; i < n; i++ {
			r := i
			if up {
				r = n - 1 - i
			}
			for _, col := range [2]int{c, c - 1} {
				if g.fix[r][col] {
					continue
				}
				bit := bi < len(bits) && bits[bi] == 1
				bi++
				m[r][col] = bit != qrMasks[mask](r, col)
			}
		}
		up = !up
	}
	data := 1<<3 | mask
	d := data << 10
	for i := 14; i > 9; i-- {
		if d>>i&1 != 0 {
			d ^= 0x537 << (i - 10)
		}
	}
	f := (data<<10 | d) ^ 0x5412
	bit := func(i int) bool { return f>>(14-i)&1 != 0 }
	for i := 0; i < 6; i++ {
		m[8][i] = bit(i)
		m[5-i][8] = bit(9 + i)
	}
	m[8][7], m[8][8], m[7][8] = bit(6), bit(7), bit(8)
	for i := 0; i < 7; i++ {
		m[n-1-i][8] = bit(i)
	}
	for i := 0; i < 8; i++ {
		m[8][n-8+i] = bit(7 + i)
	}
	return m
}

func qrPenalty(m [][]bool) int {
	n := len(m)
	score, dark := 0, 0
	finder := [11]bool{true, false, true, true, true, false, true, false, false, false, false}
	for _, at := range []func(a, b int) bool{
		func(a, b int) bool { return m[a][b] },
		func(a, b int) bool { return m[b][a] },
	} {
		for a := 0; a < n; a++ {
			run := 1
			for b := 1; b <= n; b++ {
				if b < n && at(a, b) == at(a, b-1) {
					run++
					continue
				}
				if run >= 5 {
					score += run - 2
				}
				run = 1
			}
			for b := 0; b+11 <= n; b++ {
				fwd, rev := true, true
				for k, want := range finder {
					fwd = fwd && at(a, b+k) == want
					rev = rev && at(a, b+10-k) == want
				}
				if fwd || rev {
					score += 40
				}
			}
		}
	}
	for r := 0; r < n; r++ {
		for c := 0; c < n; c++ {
			if m[r][c] {
				dark++
			}
			if r+1 < n && c+1 < n && m[r][c] == m[r][c+1] && m[r][c] == m[r+1][c] && m[r][c] == m[r+1][c+1] {
				score += 3
			}
		}
	}
	return score + qrAbs(dark*100/(n*n)-50)/5*10
}

func EncodeQR(text string) ([][]bool, error) {
	payload := []byte(text)
	for ver := 1; ver <= 20; ver++ {
		s := qrSpecs[ver]
		head := 12
		if ver > 9 {
			head = 20
		}
		if head+8*len(payload) > 8*(s.b1*s.d1+s.b2*s.d2) {
			continue
		}
		bits := qrCodewordBits(payload, ver)
		g := newQRGrid(ver)
		var best [][]bool
		bestScore := 0
		for mask := 0; mask < 8; mask++ {
			m := g.masked(bits, mask)
			if sc := qrPenalty(m); best == nil || sc < bestScore {
				best, bestScore = m, sc
			}
		}
		return best, nil
	}
	return nil, fmt.Errorf("text is too long for a QR code (%d bytes, limit 858)", len(payload))
}
