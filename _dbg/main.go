package main

import (
	"fmt"
	"image"
	"os"
	"path/filepath"
	"strings"

	captcha "github.com/tobycroft/TuuzCaptcha"
)

const ramp = " .:-=+*#%@"

func ascii(img *image.Gray, cols int) string {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	rows := h * cols / w
	if rows < 1 {
		rows = 1
	}
	var sb strings.Builder
	for ry := 0; ry < rows; ry++ {
		for rx := 0; rx < cols; rx++ {
			x := b.Min.X + rx*w/cols
			y := b.Min.Y + ry*h/rows
			v := img.GrayAt(x, y).Y
			idx := int(v) * (len(ramp) - 1) / 255
			sb.WriteByte(ramp[len(ramp)-1-idx])
		}
		sb.WriteByte('\n')
	}
	return sb.String()
}

func countDark(g *image.Gray) int {
	b := g.Bounds()
	n := 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if g.GrayAt(x, y).Y < 128 {
				n++
			}
		}
	}
	return n
}

func main() {
	c := captcha.New()
	c.Dynamic = true

	out := "_dbg/out"
	os.MkdirAll(filepath.Join(out), 0o755)

	for run := 0; run < 3; run++ {
		value, _, _ := c.Generate()
		mask, frames, _ := c.DynamicShares(value)
		integrated := captcha.Integrate(frames)

		b := mask.Bounds()
		textPx := 0
		for y := b.Min.Y; y < b.Max.Y; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				if mask.GrayAt(x, y).Y < 128 {
					textPx++
				}
			}
		}
		fmt.Printf("--- run %d  value=%q  size=%dx%d  textPx=%d frames=%d ---\n",
			run, value, b.Dx(), b.Dy(), textPx, len(frames))

		for i, fr := range frames {
			rev := 0
			for y := b.Min.Y; y < b.Max.Y; y++ {
				for x := b.Min.X; x < b.Max.X; x++ {
					if mask.GrayAt(x, y).Y < 128 && fr.GrayAt(x, y).Y < 128 {
						rev++
					}
				}
			}
			totalDark := countDark(fr)
			fmt.Printf("frame %d: reveal=%d(%.1f%%)  totalDark=%d  noise≈%d\n",
				i, rev, 100*float64(rev)/float64(textPx), totalDark, totalDark-rev)
		}

		// 仅打印前两帧 + 积分，避免刷屏
		fmt.Println("=== MASK ===")
		fmt.Print(ascii(mask, 100))
		fmt.Println("=== FRAME 0 ===")
		fmt.Print(ascii(frames[0], 100))
		fmt.Println("=== FRAME 4 ===")
		fmt.Print(ascii(frames[4], 100))
		fmt.Println("=== INTEGRATED ===")
		fmt.Print(ascii(integrated, 100))
	}
}
