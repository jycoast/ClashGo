// Command icons regenerates the desktop, Windows and tray artwork.
// Run from the repository root: go run ./tools/icons
package main

import (
	"bytes"
	"encoding/binary"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
	"path/filepath"
)

type rgba struct{ r, g, b, a float64 }

func mix(a, b rgba, t float64) rgba {
	t = math.Max(0, math.Min(1, t))
	return rgba{a.r + (b.r-a.r)*t, a.g + (b.g-a.g)*t, a.b + (b.b-a.b)*t, a.a + (b.a-a.a)*t}
}
func over(bottom, top rgba, coverage float64) rgba {
	a := top.a * coverage
	out := a + bottom.a*(1-a)
	if out == 0 {
		return rgba{}
	}
	return rgba{(top.r*a + bottom.r*bottom.a*(1-a)) / out, (top.g*a + bottom.g*bottom.a*(1-a)) / out, (top.b*a + bottom.b*bottom.a*(1-a)) / out, out}
}
func segment(x, y, ax, ay, bx, by float64) float64 {
	dx, dy := bx-ax, by-ay
	t := math.Max(0, math.Min(1, ((x-ax)*dx+(y-ay)*dy)/(dx*dx+dy*dy)))
	return math.Hypot(x-ax-t*dx, y-ay-t*dy)
}
func ring(x, y float64) float64 {
	dx, dy := x-490, y-516
	angle := math.Atan2(dy, dx)
	if math.Abs(angle) >= 42*math.Pi/180 {
		return math.Abs(math.Hypot(dx, dy) - 246)
	}
	return math.Min(math.Hypot(x-673, y-681), math.Hypot(x-673, y-351))
}
func arrow(x, y float64) float64 {
	return math.Min(segment(x, y, 460, 552, 707, 305), math.Min(segment(x, y, 563, 305, 707, 305), segment(x, y, 707, 305, 707, 449)))
}
func tile(x, y float64) float64 {
	dx, dy := math.Abs(x-512)-224, math.Abs(y-512)-224
	return math.Hypot(math.Max(dx, 0), math.Max(dy, 0)) + math.Min(math.Max(dx, dy), 0) - 224
}
func render(size int, tray bool) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	const samples = 4
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			var total rgba
			for sy := 0; sy < samples; sy++ {
				for sx := 0; sx < samples; sx++ {
					px, py := (float64(x)+(float64(sx)+.5)/samples)*1024/float64(size), (float64(y)+(float64(sy)+.5)/samples)*1024/float64(size)
					var c rgba
					if !tray {
						d := tile(px, py)
						if d <= 0 {
							c = mix(rgba{17, 42, 72, 1}, rgba{8, 19, 40, 1}, (px+py-128)/1792)
							if d > -2 {
								c = rgba{44, 73, 102, 1}
							}
						}
					} else {
						px, py = (px-512)/1.35+512, (py-512)/1.35+512
					}
					r, a := ring(px, py), arrow(px, py)
					if tray && (r < 54 || a < 50) {
						c = over(c, rgba{9, 26, 46, .9}, 1)
					}
					if r < 44 {
						c = over(c, mix(rgba{69, 130, 255, 1}, rgba{39, 232, 207, 1}, (px-py+600)/1100), 1)
					}
					if a < 36 {
						c = over(c, rgba{234, 255, 252, 1}, 1)
					}
					total.r += c.r * c.a
					total.g += c.g * c.a
					total.b += c.b * c.a
					total.a += c.a
				}
			}
			if total.a != 0 {
				img.SetNRGBA(x, y, color.NRGBA{uint8(total.r/total.a + .5), uint8(total.g/total.a + .5), uint8(total.b/total.a + .5), uint8(total.a/(samples*samples)*255 + .5)})
			}
		}
	}
	return img
}
func encode(img image.Image) []byte {
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		panic(err)
	}
	return b.Bytes()
}
func write(path string, data []byte) {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		panic(err)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		panic(err)
	}
}
func ico() []byte {
	sizes := []int{16, 24, 32, 48, 64, 128, 256}
	var header, body bytes.Buffer
	put := func(v any) {
		if err := binary.Write(&header, binary.LittleEndian, v); err != nil {
			panic(err)
		}
	}
	put(uint16(0))
	put(uint16(1))
	put(uint16(len(sizes)))
	offset := 6 + 16*len(sizes)
	for _, size := range sizes {
		data := encode(render(size, false))
		header.Write([]byte{byte(size % 256), byte(size % 256), 0, 0})
		put(uint16(1))
		put(uint16(32))
		put(uint32(len(data)))
		put(uint32(offset))
		offset += len(data)
		body.Write(data)
	}
	return append(header.Bytes(), body.Bytes()...)
}
func main() {
	root := flag.String("root", ".", "repository root")
	flag.Parse()
	if err := os.Chdir(*root); err != nil {
		panic(err)
	}
	write("resources/icon.png", encode(render(1024, false)))
	write("resources/icon.ico", ico())
	write("resources/tray.png", encode(render(64, true)))
	write("resources/icon.svg", []byte(desktopSVG))
	write("resources/tray.svg", []byte(traySVG))
	preview := image.NewNRGBA(image.Rect(0, 0, 960, 400))
	draw.Draw(preview, preview.Bounds(), image.NewUniform(color.NRGBA{R: 241, G: 245, B: 249, A: 255}), image.Point{}, draw.Src)
	draw.Draw(preview, image.Rect(480, 0, 960, 400), image.NewUniform(color.NRGBA{R: 15, G: 23, B: 42, A: 255}), image.Point{}, draw.Src)
	for _, left := range []int{0, 480} {
		draw.Draw(preview, image.Rect(left+24, 24, left+280, 280), render(256, false), image.Point{}, draw.Over)
		draw.Draw(preview, image.Rect(left+310, 40, left+438, 168), render(128, false), image.Point{}, draw.Over)
		for i, size := range []int{16, 24, 32, 48, 64} {
			x := left + 24 + i*88
			draw.Draw(preview, image.Rect(x, 310, x+size, 310+size), render(size, true), image.Point{}, draw.Over)
		}
	}
	write(".mygo/icon-preview.png", encode(preview))
	fmt.Println("Generated desktop PNG/ICO/SVG, transparent tray PNG/SVG and .mygo/icon-preview.png")
}

const desktopSVG = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1024 1024">
<defs><linearGradient id="tile" x2="1" y2="1"><stop stop-color="#112a48"/><stop offset="1" stop-color="#081328"/></linearGradient><linearGradient id="route" x1="0" y1="1" x2="1" y2="0"><stop stop-color="#4582ff"/><stop offset="1" stop-color="#27e8cf"/></linearGradient></defs>
<rect x="64" y="64" width="896" height="896" rx="224" fill="url(#tile)" stroke="#2c4966" stroke-width="2"/>
<path d="M673 681 A246 246 0 1 1 673 351" fill="none" stroke="url(#route)" stroke-width="88" stroke-linecap="round"/>
<path d="M460 552 L707 305 M563 305 H707 V449" fill="none" stroke="#eafffc" stroke-width="72" stroke-linecap="round" stroke-linejoin="round"/>
</svg>
`
const traySVG = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1024 1024">
<g transform="translate(512 512) scale(1.35) translate(-512 -512)" fill="none" stroke-linecap="round" stroke-linejoin="round">
<path d="M673 681 A246 246 0 1 1 673 351" stroke="#091a2e" stroke-width="108"/>
<path d="M460 552 L707 305 M563 305 H707 V449" stroke="#091a2e" stroke-width="100"/>
<path d="M673 681 A246 246 0 1 1 673 351" stroke="#38bddd" stroke-width="88"/>
<path d="M460 552 L707 305 M563 305 H707 V449" stroke="#eafffc" stroke-width="72"/>
</g></svg>
`
