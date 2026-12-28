package share

import (
	"bytes"
	"image/png"
	"os"
	"strings"
	"testing"
	"time"
)

// Both brand icons must parse with the path subset the rasteriser knows, and
// fill a believable share of their box: a parser that dropped a command would
// leave a sliver or nothing.
func TestMarkMasks(t *testing.T) {
	for _, p := range []string{PlatformLinux, PlatformWindows} {
		m, err := markMask(p, 30)
		if err != nil {
			t.Fatalf("%s: %v", p, err)
		}
		if m.Bounds().Dy() != 30 || m.Bounds().Dx() != 27 {
			t.Errorf("%s: mask is %v, want 27x30", p, m.Bounds())
		}
		var sum int
		for _, a := range m.Pix {
			sum += int(a)
		}
		cover := float64(sum) / 255 / float64(len(m.Pix))
		if cover < 0.15 || cover > 0.9 {
			t.Errorf("%s: mask covers %.2f of its box", p, cover)
		}
	}
	if _, err := markMask("beos", 30); err == nil {
		t.Error("an unknown platform must have no mark")
	}
}

func TestParseSVGPath(t *testing.T) {
	segs, err := parseSVGPath("M0 0h10v10H0zm20 0l5 5-5 5z")
	if err != nil {
		t.Fatal(err)
	}
	var ops []byte
	for _, s := range segs {
		ops = append(ops, s.op)
	}
	if string(ops) != "MLLLZMLLZ" {
		t.Errorf("ops = %s", ops)
	}
	// The relative move after a close starts from the subpath's start.
	if got := segs[5].pts; got[0] != 20 || got[1] != 0 {
		t.Errorf("second subpath starts at %v,%v", got[0], got[1])
	}
	// Numbers run together: "1.5.5" is 1.5 then .5, "-" starts a new one.
	segs, err = parseSVGPath("M1.5.5l-1-1c1 0 1 1 2 2s1 1 2 2")
	if err != nil {
		t.Fatal(err)
	}
	if segs[0].pts[0] != 1.5 || segs[0].pts[1] != 0.5 {
		t.Errorf("move = %v", segs[0].pts)
	}
	// The smooth curve's first control point mirrors the last one: the first
	// curve ends at (2.5,1.5) with control (1.5,0.5), so the mirror is (3.5,2.5).
	if last := segs[3]; last.op != 'C' || last.pts[0] != 3.5 || last.pts[1] != 2.5 {
		t.Errorf("smooth curve = %c %v", last.op, last.pts)
	}
	if _, err := parseSVGPath("M0 0a5 5 0 0 1 10 0"); err == nil {
		t.Error("an arc must be refused, not drawn wrong")
	}
}

// The mark is drawn left of the name on the card, and the name moves over.
func TestCardDrawsThePlatformMark(t *testing.T) {
	base := &Card{ServerName: "Saltmarrow Crossing", Game: "Windrose", State: StateRunning,
		AsOf: time.Date(2026, 12, 1, 21, 42, 0, 0, time.UTC)}
	none := renderOK(t, base, nil)
	for _, p := range []string{PlatformLinux, PlatformWindows} {
		c := *base
		c.Platform = p
		with := renderOK(t, &c, nil)
		diff := 0
		// The mark's box: 27x30 at x=64, centred on the chip row (y 64..94).
		for y := 64; y < 94; y++ {
			for x := 64; x < 91; x++ {
				if with.At(x, y) != none.At(x, y) {
					diff++
				}
			}
		}
		if diff < 150 {
			t.Errorf("%s: only %d px of the mark's box changed", p, diff)
		}
		if base.Key() == c.Key() {
			t.Errorf("%s: the cache key must change with the platform", p)
		}
		if out := os.Getenv("KRAKEN_SHARE_CARD_OUT"); out != "" {
			var buf bytes.Buffer
			if err := png.Encode(&buf, with); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(out+"-"+p+".png", buf.Bytes(), 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
}

// The page carries the mark as inline SVG with a name for a screen reader,
// and a card with no platform carries no SVG before the name.
func TestPageCarriesThePlatformMark(t *testing.T) {
	c := &Card{ServerName: "Ironwood Hold", Game: "Valheim", State: StateStopped, Platform: PlatformLinux}
	var buf bytes.Buffer
	if err := Render(&buf, c); err != nil {
		t.Fatal(err)
	}
	html := buf.String()
	if !strings.Contains(html, `<svg viewBox="0 0 448 512" role="img" aria-label="Linux"><path d="M220.8 123.3`) {
		t.Error("the Linux mark is missing from the page")
	}
	if !strings.Contains(html, `</svg>Ironwood Hold</span>`) {
		t.Error("the name must follow the mark with no stray whitespace")
	}
	c.Platform = ""
	buf.Reset()
	if err := Render(&buf, c); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(buf.String(), `aria-label="Linux"`) || !strings.Contains(buf.String(), `<span class="sp-srv">Ironwood Hold</span>`) {
		t.Error("a card with no platform must render the bare name")
	}
}

// rootTokens reads the custom properties of the first :root block in css.
func rootTokens(css string) map[string]string {
	out := map[string]string{}
	i := strings.Index(css, ":root")
	if i < 0 {
		return out
	}
	body := css[i:]
	if o := strings.IndexByte(body, '{'); o >= 0 {
		body = body[o+1:]
	}
	if c := strings.IndexByte(body, '}'); c >= 0 {
		body = body[:c]
	}
	for _, decl := range strings.Split(body, ";") {
		k, v, ok := strings.Cut(decl, ":")
		k = strings.TrimSpace(k)
		if i := strings.LastIndex(k, "*/"); i >= 0 {
			k = strings.TrimSpace(k[i+2:])
		}
		if !ok || !strings.HasPrefix(k, "--") {
			continue
		}
		out[k] = strings.ToLower(strings.Join(strings.Fields(v), " "))
	}
	return out
}

// The share page is served without house.css, so share.css carries its own
// copy of the Abyssal tokens (DESIGN.md, The Second Copy Rule). Every token
// it shares by name with the living mock must hold the mock's value, so a
// token change that forgets this file fails here.
func TestShareTokensMatchTheMock(t *testing.T) {
	mock, err := os.ReadFile("../../../design/mockups/spog-abyssal-ops.html")
	if err != nil {
		t.Skipf("the living mock is not in this checkout: %v", err)
	}
	css, err := os.ReadFile("static/share.css")
	if err != nil {
		t.Fatal(err)
	}
	want, got := rootTokens(string(mock)), rootTokens(string(css))
	shared := 0
	for k, v := range got {
		w, ok := want[k]
		if !ok {
			continue // the page's own name (--void, --violet, …)
		}
		shared++
		if v != w {
			t.Errorf("share.css %s is %q, the living mock has %q", k, v, w)
		}
	}
	if shared < 8 {
		t.Fatalf("only %d tokens compared; the :root blocks did not parse", shared)
	}
}
