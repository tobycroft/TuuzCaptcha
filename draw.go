package captcha

import (
	"image"
	"image/color"
	stddraw "image/draw"
	"math"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

// setPixel 在坐标位于画布内时写入像素。
func setPixel(img *image.NRGBA, x, y int, c color.NRGBA) {
	if x >= 0 && x < img.Bounds().Dx() && y >= 0 && y < img.Bounds().Dy() {
		img.SetNRGBA(x, y, c)
	}
}

// fillSolid 用单一颜色填充整张画布。
func fillSolid(img *image.NRGBA, c color.NRGBA) {
	stddraw.Draw(img, img.Bounds(), image.NewUniform(c), image.Point{}, stddraw.Src)
}

// drawLine 使用 Bresenham 算法画线。
func drawLine(img *image.NRGBA, x0, y0, x1, y1 int, c color.NRGBA) {
	dx, dy := abs(x1-x0), abs(y1-y0)
	sx, sy := 1, 1
	if x0 > x1 {
		sx = -1
	}
	if y0 > y1 {
		sy = -1
	}
	err := dx - dy
	for {
		setPixel(img, x0, y0, c)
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

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// fillRect 填充一个矩形区域。
func fillRect(img *image.NRGBA, x1, y1, x2, y2 int, c color.NRGBA) {
	for y := y1; y <= y2; y++ {
		for x := x1; x <= x2; x++ {
			setPixel(img, x, y, c)
		}
	}
}

// fillEllipse 填充一个椭圆区域。
func fillEllipse(img *image.NRGBA, cx, cy, w, h int, c color.NRGBA) {
	if w <= 0 || h <= 0 {
		return
	}
	rx, ry := float64(w)/2, float64(h)/2
	for y := -int(ry); y <= int(ry); y++ {
		for x := -int(rx); x <= int(rx); x++ {
			if float64(x*x)/(rx*rx)+float64(y*y)/(ry*ry) <= 1 {
				setPixel(img, cx+x, cy+y, c)
			}
		}
	}
}

// fillTriangle 使用重心坐标填充三角形。
func fillTriangle(img *image.NRGBA, x1, y1, x2, y2, x3, y3 int, c color.NRGBA) {
	minX := minInt(x1, minInt(x2, x3))
	maxX := maxInt(x1, maxInt(x2, x3))
	minY := minInt(y1, minInt(y2, y3))
	maxY := maxInt(y1, maxInt(y2, y3))
	d := float64((y2-y3)*(x1-x3) + (x3-x2)*(y1-y3))
	if d == 0 {
		return
	}
	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			l1 := float64((y2-y3)*(x-x3)+(x3-x2)*(y-y3)) / d
			l2 := float64((y3-y1)*(x-x3)+(x1-x3)*(y-y3)) / d
			l3 := 1 - l1 - l2
			if l1 >= 0 && l2 >= 0 && l3 >= 0 {
				setPixel(img, x, y, c)
			}
		}
	}
}

// loadFontFace 从内嵌资源中读取指定路径的字体并创建指定字号的 Face。
func loadFontFace(path string, size float64) (font.Face, error) {
	data, err := assetsFS.ReadFile(path)
	if err != nil {
		return nil, err
	}
	f, err := opentype.Parse(data)
	if err != nil {
		return nil, err
	}
	return opentype.NewFace(f, &opentype.FaceOptions{
		Size:    size,
		DPI:     72,
		Hinting: font.HintingFull,
	})
}

// drawGlyph 以 (cx, cy) 为中心绘制单个字符，并按角度旋转（绕字形中心）。
func drawGlyph(img *image.NRGBA, ch rune, cx, cy int, angleDeg int, ink color.NRGBA, face font.Face) {
	m := face.Metrics()
	ascent := m.Ascent.Ceil()
	descent := m.Descent.Ceil()
	adv := font.MeasureString(face, string(ch)).Ceil()
	if adv <= 0 {
		adv = ascent
	}

	pad := 8
	tw := adv + pad*2
	th := ascent + descent + pad*2

	tmp := image.NewNRGBA(image.Rect(0, 0, tw, th))
	d := &font.Drawer{
		Dst:  tmp,
		Src:  image.NewUniform(ink),
		Face: face,
		Dot:  fixed.P(pad, pad+ascent),
	}
	d.DrawString(string(ch))

	if angleDeg != 0 {
		tmp = rotateAround(tmp, float64(tw)/2, float64(th)/2, float64(angleDeg)*math.Pi/180)
	}

	ox := cx - tw/2
	oy := cy - th/2
	stddraw.Draw(img, img.Bounds().Add(image.Pt(ox, oy)), tmp, image.Point{}, stddraw.Over)
}
