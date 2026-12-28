package share

import (
	_ "embed"
	"fmt"
	"image"
	"image/color"
	"math"
	"strconv"
	"strings"
	"sync"

	"golang.org/x/image/vector"
)

// The platform mark (#482): which operating system the server runs on, set
// before its name on the share page and the card image. Linux is the penguin
// (Tux), never a terminal glyph (PRODUCT.md); linux-wine is still a Linux
// server. The artwork is Font Awesome Free's brand icons, CC BY 4.0, kept
// byte-for-byte in assets/ with their licence comment; see
// assets/FONTAWESOME.md.

// Platform values a Card carries. Empty draws no mark.
const (
	PlatformLinux   = "linux"
	PlatformWindows = "windows"
)

//go:embed assets/fa-linux.svg
var faLinuxSVG string

//go:embed assets/fa-windows.svg
var faWindowsSVG string

// markBoxW and markBoxH are the brand icons' shared viewBox, "0 0 448 512".
const markBoxW, markBoxH = 448.0, 512.0

// svgPathData returns the d attribute of an icon file's single path.
func svgPathData(svg string) string {
	const open = ` d="`
	i := strings.Index(svg, open)
	if i < 0 {
		return ""
	}
	rest := svg[i+len(open):]
	j := strings.IndexByte(rest, '"')
	if j < 0 {
		return ""
	}
	return rest[:j]
}

// markPath is the SVG path data of a platform's mark, or "" for none.
func markPath(platform string) string {
	switch platform {
	case PlatformLinux:
		return svgPathData(faLinuxSVG)
	case PlatformWindows:
		return svgPathData(faWindowsSVG)
	}
	return ""
}

// PlatformPath is the mark's path data for the page's inline SVG.
func (c *Card) PlatformPath() string { return markPath(c.Platform) }

// PlatformLabel names the platform for assistive technology.
func (c *Card) PlatformLabel() string {
	switch c.Platform {
	case PlatformLinux:
		return "Linux"
	case PlatformWindows:
		return "Windows"
	}
	return ""
}

// pathSeg is one absolute segment of a parsed path: 'M', 'L', 'C' or 'Z',
// with the points the vector rasteriser takes.
type pathSeg struct {
	op  byte
	pts [6]float32
}

// parseSVGPath reads the subset of SVG path syntax the brand icons use —
// M L H V C S Z, absolute and relative — into absolute segments. Anything
// else (arcs, quadratics) is an error rather than a silently wrong shape.
func parseSVGPath(d string) ([]pathSeg, error) {
	var segs []pathSeg
	var cx, cy, sx, sy float64 // current point, subpath start
	var lcx, lcy float64       // last cubic's second control point
	lastCubic := false
	i := 0
	num := func() (float64, error) {
		for i < len(d) && (d[i] == ' ' || d[i] == ',' || d[i] == '\n' || d[i] == '\t') {
			i++
		}
		start := i
		if i < len(d) && (d[i] == '-' || d[i] == '+') {
			i++
		}
		dot := false
		for i < len(d) {
			ch := d[i]
			if ch >= '0' && ch <= '9' {
				i++
			} else if ch == '.' && !dot {
				dot = true
				i++
			} else {
				break
			}
		}
		if start == i {
			return 0, fmt.Errorf("svg path: number expected at %d", start)
		}
		return strconv.ParseFloat(d[start:i], 64)
	}
	more := func() bool {
		for i < len(d) && (d[i] == ' ' || d[i] == ',' || d[i] == '\n' || d[i] == '\t') {
			i++
		}
		if i >= len(d) {
			return false
		}
		ch := d[i]
		return ch == '-' || ch == '+' || ch == '.' || (ch >= '0' && ch <= '9')
	}
	nums := func(n int) ([]float64, error) {
		out := make([]float64, n)
		for k := range out {
			v, err := num()
			if err != nil {
				return nil, err
			}
			out[k] = v
		}
		return out, nil
	}
	for {
		for i < len(d) && (d[i] == ' ' || d[i] == ',' || d[i] == '\n' || d[i] == '\t') {
			i++
		}
		if i >= len(d) {
			break
		}
		cmd := d[i]
		i++
		rel := cmd >= 'a' && cmd <= 'z'
		first := true
		for first || more() {
			wasCubic := lastCubic
			lastCubic = false
			switch cmd {
			case 'M', 'm':
				v, err := nums(2)
				if err != nil {
					return nil, err
				}
				if rel {
					v[0], v[1] = v[0]+cx, v[1]+cy
				}
				cx, cy = v[0], v[1]
				if first {
					sx, sy = cx, cy
					segs = append(segs, pathSeg{op: 'M', pts: [6]float32{float32(cx), float32(cy)}})
				} else {
					// Pairs after the first are implicit line-tos.
					segs = append(segs, pathSeg{op: 'L', pts: [6]float32{float32(cx), float32(cy)}})
				}
			case 'L', 'l':
				v, err := nums(2)
				if err != nil {
					return nil, err
				}
				if rel {
					v[0], v[1] = v[0]+cx, v[1]+cy
				}
				cx, cy = v[0], v[1]
				segs = append(segs, pathSeg{op: 'L', pts: [6]float32{float32(cx), float32(cy)}})
			case 'H', 'h':
				v, err := num()
				if err != nil {
					return nil, err
				}
				if rel {
					v += cx
				}
				cx = v
				segs = append(segs, pathSeg{op: 'L', pts: [6]float32{float32(cx), float32(cy)}})
			case 'V', 'v':
				v, err := num()
				if err != nil {
					return nil, err
				}
				if rel {
					v += cy
				}
				cy = v
				segs = append(segs, pathSeg{op: 'L', pts: [6]float32{float32(cx), float32(cy)}})
			case 'C', 'c', 'S', 's':
				var v []float64
				var err error
				if cmd == 'C' || cmd == 'c' {
					v, err = nums(6)
				} else {
					// Smooth: the first control point mirrors the last one.
					var t []float64
					t, err = nums(4)
					if err == nil {
						x1, y1 := cx, cy
						if wasCubic {
							x1, y1 = 2*cx-lcx, 2*cy-lcy
						}
						if rel {
							x1, y1 = x1-cx, y1-cy
						}
						v = append([]float64{x1, y1}, t...)
					}
				}
				if err != nil {
					return nil, err
				}
				if rel {
					for k := 0; k < 6; k += 2 {
						v[k], v[k+1] = v[k]+cx, v[k+1]+cy
					}
				}
				segs = append(segs, pathSeg{op: 'C', pts: [6]float32{
					float32(v[0]), float32(v[1]), float32(v[2]), float32(v[3]), float32(v[4]), float32(v[5])}})
				lcx, lcy = v[2], v[3]
				cx, cy = v[4], v[5]
				lastCubic = true
			case 'Z', 'z':
				segs = append(segs, pathSeg{op: 'Z'})
				cx, cy = sx, sy
			default:
				return nil, fmt.Errorf("svg path: command %q is not supported", string(cmd))
			}
			first = false
			if cmd == 'Z' || cmd == 'z' {
				break
			}
		}
	}
	return segs, nil
}

type markKey struct {
	platform string
	h        int
}

var (
	markMu    sync.Mutex
	markSegs  = map[string][]pathSeg{}
	markMasks = map[markKey]*image.Alpha{}
)

// markMask rasterises a platform's mark h px tall, filled, as coverage. The
// result is cached: a card asks for one size.
func markMask(platform string, h int) (*image.Alpha, error) {
	markMu.Lock()
	defer markMu.Unlock()
	key := markKey{platform, h}
	if m, ok := markMasks[key]; ok {
		return m, nil
	}
	segs, ok := markSegs[platform]
	if !ok {
		d := markPath(platform)
		if d == "" {
			return nil, fmt.Errorf("share: no mark for platform %q", platform)
		}
		var err error
		if segs, err = parseSVGPath(d); err != nil {
			return nil, err
		}
		markSegs[platform] = segs
	}
	s := float32(h) / markBoxH
	w := int(math.Ceil(markBoxW * float64(s)))
	z := vector.NewRasterizer(w, h)
	for _, sg := range segs {
		p := sg.pts
		switch sg.op {
		case 'M':
			z.MoveTo(p[0]*s, p[1]*s)
		case 'L':
			z.LineTo(p[0]*s, p[1]*s)
		case 'C':
			z.CubeTo(p[0]*s, p[1]*s, p[2]*s, p[3]*s, p[4]*s, p[5]*s)
		case 'Z':
			z.ClosePath()
		}
	}
	m := image.NewAlpha(image.Rect(0, 0, w, h))
	z.Draw(m, m.Bounds(), image.Opaque, image.Point{})
	markMasks[key] = m
	return m, nil
}

// drawMark paints the platform's mark with its top-left at (x, y), h px tall,
// and returns the width it took (0 when the platform has no mark).
func drawMark(img *image.RGBA, platform string, x, y float64, h int, col color.RGBA) float64 {
	if platform == "" {
		return 0
	}
	m, err := markMask(platform, h)
	if err != nil {
		return 0
	}
	b := m.Bounds()
	for py := 0; py < b.Dy(); py++ {
		for px := 0; px < b.Dx(); px++ {
			if a := m.Pix[m.PixOffset(px, py)]; a > 0 {
				blend(img, int(x)+px, int(y)+py, col, float64(a)/255)
			}
		}
	}
	return float64(b.Dx())
}
