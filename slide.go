package captcha

import (
	"image"
	"image/color"
)

const (
	// SlideWidth 滑动验证码背景图宽度。
	SlideWidth = 300
	// SlideHeight 滑动验证码背景图高度。
	SlideHeight = 150
	// BlockSize 滑动验证码滑块边长。
	BlockSize = 40
)

// SlideShape 描述滑块在背景图中的几何信息，供调用方渲染前端响应使用。
type SlideShape struct {
	X, Y, W, H      int
	Bulge           int
	PadTop, PadLeft int
}

// shapeMask 复刻 PHP SlideCaptcha::getShapeMask。
// 每条边可以是凸起（+1）或凹陷（-1），返回不透明掩码及其四周留白。
func shapeMask(size, radius, s, topB, rightB, botB, leftB int) (mask [][]bool, w, h, padL, padR, padT, padBot int) {
	if leftB == 1 {
		padL = s + radius
	}
	if rightB == 1 {
		padR = s + radius
	}
	if topB == 1 {
		padT = s + radius
	}
	if botB == 1 {
		padBot = s + radius
	}
	w, h = size+padL+padR, size+padT+padBot
	r2 := float64(radius * radius)

	inCircle := func(x, y, cx, cy float64) bool {
		dx, dy := x-cx, y-cy
		return dx*dx+dy*dy <= r2
	}
	topCx, topCy := float64(s+radius), float64(-radius)
	botCx, botCy := float64(size)/2, float64(size+radius)
	rightCx, rightCy := float64(size+radius), float64(s+radius)
	leftCx, leftCy := float64(-radius), float64(s+radius)
	topCavCx, topCavCy := float64(s+radius), float64(radius)
	botCavCx, botCavCy := float64(size)/2, float64(size-radius)
	rightCavCx, rightCavCy := float64(size-radius), float64(s+radius)
	leftCavCx, leftCavCy := float64(radius), float64(s+radius)

	mask = make([][]bool, h)
	for my := 0; my < h; my++ {
		mask[my] = make([]bool, w)
		ly := my - padT
		for mx := 0; mx < w; mx++ {
			lx := mx - padL
			inRect := lx >= 0 && lx < size && ly >= 0 && ly < size
			inBulge := (topB == 1 && inCircle(float64(lx), float64(ly), topCx, topCy)) ||
				(botB == 1 && inCircle(float64(lx), float64(ly), botCx, botCy)) ||
				(rightB == 1 && inCircle(float64(lx), float64(ly), rightCx, rightCy)) ||
				(leftB == 1 && inCircle(float64(lx), float64(ly), leftCx, leftCy))
			inCav := (topB == -1 && inCircle(float64(lx), float64(ly), topCavCx, topCavCy)) ||
				(botB == -1 && inCircle(float64(lx), float64(ly), botCavCx, botCavCy)) ||
				(rightB == -1 && inCircle(float64(lx), float64(ly), rightCavCx, rightCavCy)) ||
				(leftB == -1 && inCircle(float64(lx), float64(ly), leftCavCx, leftCavCy))
			mask[my][mx] = (inRect || inBulge) && !inCav
		}
	}
	return
}

// isEdge 判断掩码中的像素是否位于形状边缘（上下左右任一相邻像素不在掩码内）。
func isEdge(mask [][]bool, x, y int) bool {
	h, w := len(mask), len(mask[0])
	for _, dy := range []int{-1, 1} {
		ny := y + dy
		if ny < 0 || ny >= h || !mask[ny][x] {
			return true
		}
	}
	for _, dx := range []int{-1, 1} {
		nx := x + dx
		if nx < 0 || nx >= w || !mask[y][nx] {
			return true
		}
	}
	return false
}

// drawHole 在背景图上挖出透明空洞，并在边缘绘制深色描边。
func drawHole(bg *image.NRGBA, mask [][]bool, x, y, padL, padT int) {
	h, w := len(mask), len(mask[0])
	startX, startY := x-padL, y-padT
	outline := color.NRGBA{R: 20, G: 20, B: 20, A: 255}
	for my := 0; my < h; my++ {
		by := startY + my
		if by < 0 || by >= bg.Bounds().Dy() {
			continue
		}
		for mx := 0; mx < w; mx++ {
			if !mask[my][mx] {
				continue
			}
			bx := startX + mx
			if bx < 0 || bx >= bg.Bounds().Dx() {
				continue
			}
			if isEdge(mask, mx, my) {
				setPixel(bg, bx, by, outline)
			} else {
				setPixel(bg, bx, by, color.NRGBA{})
			}
		}
	}
}

// SlideImage 生成滑动验证码：返回背景图、滑块图以及滑块几何信息。
// 背景图带凸起/凹陷形状的镂空与 1~2 个干扰空洞，滑块图为对应形状的彩色块。
func SlideImage() (*image.NRGBA, *image.NRGBA, SlideShape, error) {
	bg := image.NewNRGBA(image.Rect(0, 0, SlideWidth, SlideHeight))

	// createBackground：纯色基色 + 椭圆、直线、矩形干扰。
	base := color.NRGBA{R: uint8(randInt(80, 180)), G: uint8(randInt(80, 180)), B: uint8(randInt(80, 180)), A: 255}
	fillSolid(bg, base)
	for i := 0; i < 30; i++ {
		c := color.NRGBA{R: uint8(randInt(0, 255)), G: uint8(randInt(0, 255)), B: uint8(randInt(0, 255)), A: 255}
		fillEllipse(bg, randInt(0, SlideWidth-1), randInt(0, SlideHeight-1), randInt(3, 25), randInt(3, 25), c)
	}
	for i := 0; i < 8; i++ {
		c := color.NRGBA{R: uint8(randInt(0, 255)), G: uint8(randInt(0, 255)), B: uint8(randInt(0, 255)), A: 255}
		drawLine(bg, randInt(0, SlideWidth-1), randInt(0, SlideHeight-1), randInt(0, SlideWidth-1), randInt(0, SlideHeight-1), c)
	}
	for i := 0; i < 10; i++ {
		c := color.NRGBA{R: uint8(randInt(50, 200)), G: uint8(randInt(50, 200)), B: uint8(randInt(50, 200)), A: 255}
		x, y := randInt(0, SlideWidth-31), randInt(0, SlideHeight-21)
		fillRect(bg, x, y, x+randInt(10, 50), y+randInt(5, 30), c)
	}

	// 随机形状：四边各自随机为凸起 / 凹陷 / 平直。
	topB, rightB, botB, leftB := randInt(-1, 1), randInt(-1, 1), randInt(-1, 1), randInt(-1, 1)
	radius := 9
	s := BlockSize / 4
	mask, mw, mh, padL, padR, padT, padBot := shapeMask(BlockSize, radius, s, topB, rightB, botB, leftB)

	minX := BlockSize + 10
	maxX := SlideWidth - BlockSize - 10 - padR
	x := randInt(minX, maxX)
	y := randInt(padT+2, SlideHeight-BlockSize-2-padBot)

	// createBlock：把背景图中掩码覆盖的区域拷贝成透明滑块。
	block := image.NewNRGBA(image.Rect(0, 0, mw, mh))
	startX, startY := x-padL, y-padT
	for my := 0; my < mh; my++ {
		by := startY + my
		if by < 0 || by >= bg.Bounds().Dy() {
			continue
		}
		for mx := 0; mx < mw; mx++ {
			if !mask[my][mx] {
				continue
			}
			bx := startX + mx
			if bx < 0 || bx >= bg.Bounds().Dx() {
				continue
			}
			block.SetNRGBA(mx, my, bg.NRGBAAt(bx, by))
		}
	}
	// 滑块边缘画浅灰色描边。
	for my := 0; my < mh; my++ {
		for mx := 0; mx < mw; mx++ {
			if mask[my][mx] && isEdge(mask, mx, my) {
				block.SetNRGBA(mx, my, color.NRGBA{R: 235, G: 235, B: 235, A: 255})
			}
		}
	}

	// 在背景图挖出真实空洞。
	drawHole(bg, mask, x, y, padL, padT)

	// 1~2 个干扰空洞：尺寸略小、同一行、至少距离 60px。
	numDecoys := randInt(1, 2)
	for i := 0; i < numDecoys; i++ {
		decoySize := randInt(25, 32)
		decoyS := decoySize / 4
		decoyR := decoySize / 4
		if decoyR < 6 {
			decoyR = 6
		}
		decoyMask, _, _, dPadL, dPadR, dPadT, _ := shapeMask(decoySize, decoyR, decoyS, randInt(-1, 1), randInt(-1, 1), randInt(-1, 1), randInt(-1, 1))
		decoyY := y + randInt(-5, 5)
		if decoyY < dPadT+2 {
			decoyY = dPadT + 2
		}
		if decoyY > SlideHeight-decoySize-2 {
			decoyY = SlideHeight - decoySize - 2
		}
		dMinX, dMaxX := BlockSize+5, SlideWidth-decoySize-5-dPadR
		decoyX := randInt(dMinX, dMaxX)
		if abs(decoyX-x) < 60 {
			if decoyX < x {
				if v := x - 60 - randInt(0, 20); v >= dMinX {
					decoyX = v
				} else {
					decoyX = dMinX
				}
			} else {
				if v := x + 60 + randInt(0, 20); v <= dMaxX {
					decoyX = v
				} else {
					decoyX = dMaxX
				}
			}
		}
		drawHole(bg, decoyMask, decoyX, decoyY, dPadL, dPadT)
	}

	shape := SlideShape{X: x, Y: y, W: mw, H: mh, Bulge: topB, PadTop: padT, PadLeft: padL}
	return bg, block, shape, nil
}
