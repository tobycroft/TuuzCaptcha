package captcha

import (
	"image"
	"image/color"
	mrand "math/rand"
	"strings"
)

const (
	// ClickWidth 点击验证码背景图宽度。
	ClickWidth = 300
	// ClickHeight 点击验证码背景图高度。
	ClickHeight = 200
)

// ClickTarget 点击验证码的目标文字及坐标（按提示顺序）。
type ClickTarget struct {
	Char string `json:"char"`
	X    int    `json:"x"`
	Y    int    `json:"y"`
}

// ClickImage 生成中文点击验证码：返回背景图、目标坐标与提示语。
// 目标与干扰字来自同一字池，使用内嵌中文字体（assets/zhttfs/1.otf）渲染。
func ClickImage() (*image.NRGBA, []ClickTarget, string, error) {
	img := image.NewNRGBA(image.Rect(0, 0, ClickWidth, ClickHeight))

	// 背景：从随机浅色基色开始的纵向渐变。
	baseR, baseG, baseB := randInt(200, 240), randInt(200, 240), randInt(200, 240)
	for y := 0; y < ClickHeight; y++ {
		factor := float64(y) / float64(ClickHeight)
		c := color.NRGBA{
			R: uint8(float64(baseR) - factor*25),
			G: uint8(float64(baseG) - factor*25),
			B: uint8(float64(baseB) - factor*25),
			A: 255,
		}
		drawLine(img, 0, y, ClickWidth-1, y, c)
	}

	// 8 条彩色条纹。
	for i := 0; i < 8; i++ {
		c := color.NRGBA{R: uint8(randInt(150, 220)), G: uint8(randInt(150, 220)), B: uint8(randInt(150, 220)), A: 255}
		sx, sy := randInt(0, ClickWidth-1), randInt(0, ClickHeight-1)
		drawLine(img, sx, sy, sx+randInt(-100, 100), sy+randInt(-50, 50), c)
	}

	// 目标字与干扰字。
	pool := []rune("天地人日水火山石木金土风云雨雪花草鸟鱼马牛羊龙虎门车船笔心目耳足田禾米果星光雷电河海湖林森叶春夏秋冬东西南北中国大小多少上下左右前后红黄蓝绿白黑高低长短男女老学生师医乐舞歌画文字语数科技网信")
	shuffled := append([]rune{}, pool...)
	mrand.Shuffle(len(shuffled), func(i, j int) { shuffled[i], shuffled[j] = shuffled[j], shuffled[i] })
	numTargets := randInt(2, 3)
	numDistractors := randInt(3, 4)
	targetChars := shuffled[:numTargets]
	distractors := shuffled[numTargets : numTargets+numDistractors]
	all := append(append([]rune{}, targetChars...), distractors...)
	mrand.Shuffle(len(all), func(i, j int) { all[i], all[j] = all[j], all[i] })

	face, err := loadFontFace("assets/zhttfs/1.otf", 28)
	if err != nil {
		return nil, nil, "", err
	}

	charSize := int(28 * 1.5)
	margin := 20
	type pos struct {
		ch   string
		x, y int
	}
	positions := make([]pos, 0, len(all))
	type rect struct{ x1, y1, x2, y2 int }
	used := make([]rect, 0, len(all))

	for _, ch := range all {
		placed := false
		for attempt := 0; attempt < 50; attempt++ {
			cx := randInt(margin+charSize/2, ClickWidth-margin-charSize/2)
			cy := randInt(margin+charSize/2, ClickHeight-margin-charSize/2)
			rc := rect{cx - charSize/2, cy - charSize/2, cx + charSize/2, cy + charSize/2}
			overlap := false
			for _, u := range used {
				if !(rc.x2 < u.x1 || rc.x1 > u.x2 || rc.y2 < u.y1 || rc.y1 > u.y2) {
					overlap = true
					break
				}
			}
			if overlap {
				continue
			}
			used = append(used, rc)
			ink := color.NRGBA{R: uint8(randInt(20, 80)), G: uint8(randInt(20, 80)), B: uint8(randInt(20, 80)), A: 255}
			drawGlyph(img, ch, cx, cy, randInt(-15, 15), ink, face)
			positions = append(positions, pos{string(ch), cx, cy})
			placed = true
			break
		}
		if !placed {
			cx := randInt(margin+charSize/2, ClickWidth-margin-charSize/2)
			cy := randInt(margin+charSize/2, ClickHeight-margin-charSize/2)
			ink := color.NRGBA{R: uint8(randInt(20, 80)), G: uint8(randInt(20, 80)), B: uint8(randInt(20, 80)), A: 255}
			drawGlyph(img, ch, cx, cy, randInt(-15, 15), ink, face)
			positions = append(positions, pos{string(ch), cx, cy})
		}
	}

	targets := make([]ClickTarget, 0, numTargets)
	for _, t := range targetChars {
		for _, p := range positions {
			if p.ch == string(t) {
				targets = append(targets, ClickTarget{Char: p.ch, X: p.x, Y: p.y})
				break
			}
		}
	}

	addClickNoise(img)
	tip := "请依次点击：" + strings.Join(charsToStrings(targetChars), "、")
	return img, targets, tip, nil
}

func charsToStrings(chars []rune) []string {
	out := make([]string, 0, len(chars))
	for _, c := range chars {
		out = append(out, string(c))
	}
	return out
}

// addClickNoise 添加圆点、曲线、矩形、椭圆、三角形与像素噪声。
func addClickNoise(img *image.NRGBA) {
	for i := 0; i < 50; i++ {
		c := color.NRGBA{R: uint8(randInt(150, 220)), G: uint8(randInt(150, 220)), B: uint8(randInt(150, 220)), A: 255}
		cx, cy := randInt(0, ClickWidth-1), randInt(0, ClickHeight-1)
		size := randInt(2, 6)
		fillEllipse(img, cx, cy, size, size, c)
	}
	for i := 0; i < 6; i++ {
		c := color.NRGBA{R: uint8(randInt(120, 200)), G: uint8(randInt(120, 200)), B: uint8(randInt(120, 200)), A: 255}
		sx, sy := randInt(0, ClickWidth/2), randInt(0, ClickHeight-1)
		mx, my := sx+randInt(20, 80), sy+randInt(-30, 30)
		ex, ey := mx+randInt(20, 80), my+randInt(-30, 30)
		px, py := sx, sy
		for s := 1; s <= 20; s++ {
			t := float64(s) / 20
			x := int(float64(sx)*(1-t)*(1-t) + float64(mx)*2*(1-t)*t + float64(ex)*t*t)
			y := int(float64(sy)*(1-t)*(1-t) + float64(my)*2*(1-t)*t + float64(ey)*t*t)
			drawLine(img, px, py, x, y, c)
			px, py = x, y
		}
	}
	for i := 0; i < 12; i++ {
		c := color.NRGBA{R: uint8(randInt(170, 230)), G: uint8(randInt(170, 230)), B: uint8(randInt(170, 230)), A: 255}
		x1, y1 := randInt(0, ClickWidth-30), randInt(0, ClickHeight-20)
		fillRect(img, x1, y1, x1+randInt(10, 45), y1+randInt(8, 33), c)
	}
	for i := 0; i < 8; i++ {
		c := color.NRGBA{R: uint8(randInt(160, 220)), G: uint8(randInt(160, 220)), B: uint8(randInt(160, 220)), A: 255}
		cx, cy := randInt(10, ClickWidth-10), randInt(10, ClickHeight-10)
		fillEllipse(img, cx, cy, randInt(15, 45), randInt(10, 30), c)
	}
	for i := 0; i < 4; i++ {
		c := color.NRGBA{R: uint8(randInt(150, 210)), G: uint8(randInt(150, 210)), B: uint8(randInt(150, 210)), A: 255}
		bx, by := randInt(20, ClickWidth-60), randInt(20, ClickHeight-40)
		p1x, p1y := bx+randInt(-20, 20), by+randInt(-25, -5)
		p2x, p2y := bx+randInt(-25, -5), by+randInt(5, 25)
		p3x, p3y := bx+randInt(5, 25), by+randInt(5, 25)
		fillTriangle(img, p1x, p1y, p2x, p2y, p3x, p3y, c)
	}
	for i := 0; i < 300; i++ {
		c := color.NRGBA{R: uint8(randInt(160, 230)), G: uint8(randInt(160, 230)), B: uint8(randInt(160, 230)), A: 255}
		setPixel(img, randInt(0, ClickWidth-1), randInt(0, ClickHeight-1), c)
	}
}
