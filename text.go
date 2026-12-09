package captcha

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	stddraw "image/draw"
	"image/gif"
	"image/png"
	"math"
	"math/rand"
	"strconv"
	"strings"
	"time"

	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

// 与 AOSSTP8 的 GifCaptcha 默认尺寸保持一致：
//
//	imageW = length * fontSize * 1.8 = 4 * 30 * 1.8 = 216
//	imageH = fontSize * 2.5          = 30 * 2.5     = 75
const (
	textImageW = 216
	textImageH = 75
	fontSize   = 30
)

var (
	textAlphabet = "2345678abcdefhijkmnpqrstuvwxyzABCDEFGHJKLMNPQRTUVWXY"
	numberSet    = "0123456789"
	letterSet    = "QWERTYUIOPASDFGHJKLZXCVBNM"
	chineseSet   = []rune("天地人日月山水火木金土中")
	// AOSSTP8 的 GifCaptcha codeSet：数字 + 大写字母。
	characterSet = "0123456789QWERTYUIOPASDFGHJKLZXCVBNM"
)

// phpBackground 与 think-captcha 默认背景色一致。
var phpBackground = color.NRGBA{R: 243, G: 251, B: 254, A: 255}

func newRand() *rand.Rand {
	return rand.New(rand.NewSource(time.Now().UnixNano()))
}

// randomString 从 alphabet 中随机抽取 length 个字符。
func randomString(alphabet string, length int) string {
	runes := []rune(alphabet)
	out := make([]rune, length)
	for i := range out {
		out[i] = runes[randInt(0, len(runes)-1)]
	}
	return string(out)
}

// randomRune 从 rune 切片中随机抽取一个字符。
func randomRune(set []rune) rune {
	return set[randInt(0, len(set)-1)]
}

// TextImage 生成一张完整的验证码主图（think-captcha 布局：逐字形随机 TTF、
// 正弦曲线、灰色噪声），并返回答案。typ 支持 text/number/letters/chinese/math。
func TextImage(typ string) (*image.NRGBA, string, error) {
	r := newRand()
	img := image.NewNRGBA(image.Rect(0, 0, textImageW, textImageH))

	fillSolid(img, phpBackground)
	ink := color.NRGBA{
		R: uint8(r.Intn(150) + 1),
		G: uint8(r.Intn(150) + 1),
		B: uint8(r.Intn(150) + 1),
		A: 255,
	}

	var code, answer string
	switch typ {
	case "number":
		code = randomString(numberSet, 4)
		answer = code
	case "letters":
		code = randomString(letterSet, 4)
		answer = code
	case "chinese":
		code = string([]rune{randomRune(chineseSet), randomRune(chineseSet)})
		answer = code
	case "math":
		a, b := r.Intn(30)+1, r.Intn(9)+1
		// 随机生成加法或减法算式；减法时保证结果非负。
		if r.Intn(2) == 0 {
			code = fmt.Sprintf("%d + %d = ", a, b)
			answer = strconv.Itoa(a + b)
		} else {
			if a < b {
				a, b = b, a
			}
			code = fmt.Sprintf("%d - %d = ", a, b)
			answer = strconv.Itoa(a - b)
		}
	default:
		code = randomString(textAlphabet, 4)
		answer = code
	}

	// think-captcha 绘制顺序：先干扰项，后字形。
	writeNoise(img, r)
	writeCurve(img, ink, fontSize, r)

	chars := []rune(code)
	switch typ {
	case "chinese":
		face, err := loadFontFace("assets/zhttfs/1.otf", float64(fontSize))
		if err != nil {
			return nil, "", err
		}
		for i, ch := range chars {
			x := fontSize * (i + 1) * 3 / 2
			y := fontSize + r.Intn(11) + 10
			drawCharWithFace(img, ch, fontSize, r.Intn(81)-40, x, y, ink, face)
		}
	case "math":
		// 算式较长，使用紧凑间距绘制；仅施加小角度旋转，兼顾辨识度与防 OCR。
		step := int(float64(fontSize) * 0.8)
		for i, ch := range chars {
			x := step * (i + 1)
			y := fontSize + r.Intn(11) + 10
			drawTTFChar(img, ch, fontSize, r.Intn(25)-12, x, y, ink, r)
		}
	default:
		for i, ch := range chars {
			x := fontSize * (i + 1) * 3 / 2
			y := fontSize + r.Intn(11) + 10
			drawTTFChar(img, ch, fontSize, r.Intn(81)-40, x, y, ink, r)
		}
	}
	return img, answer, nil
}

// gifPalette 返回 216 色 Web 安全调色板，用于将帧量化到 GIF 索引色空间。
func gifPalette() color.Palette {
	p := make(color.Palette, 0, 216)
	levels := []uint8{0, 51, 102, 153, 204, 255}
	for _, r := range levels {
		for _, g := range levels {
			for _, b := range levels {
				p = append(p, color.RGBA{R: r, G: g, B: b, A: 255})
			}
		}
	}
	return p
}

// GIFData 复现 AOSSTP8 的持久化模式：将主图切成 6px 竖条，并在 8 帧中每帧散布
// strips 条竖条（<=0 时默认 4，可设为 6、8 等，竖条会均匀分布到各帧）。人眼通过
// 视觉暂留还原稳定答案，单帧仅显示散布的竖条。
func GIFData(img *image.NRGBA, fast bool, strips int) ([]byte, error) {
	const (
		columnWidth = 6
		frameCount  = 8
	)
	if strips <= 0 {
		strips = 4
	}
	delay := 3 // 30ms，对应 gif.php 持久化模式 frameDelay
	if fast {
		delay = 2
	}

	w := img.Bounds().Dx()
	h := img.Bounds().Dy()
	totalColumns := int(math.Ceil(float64(w) / float64(columnWidth)))
	pal := gifPalette()
	anim := &gif.GIF{LoopCount: 0}
	for f := 0; f < frameCount; f++ {
		frame := image.NewPaletted(image.Rect(0, 0, w, h), pal)
		stddraw.Draw(frame, frame.Bounds(), &image.Uniform{C: phpBackground}, image.Point{}, stddraw.Src)
		for s := 0; s < strips; s++ {
			col := (f + s*frameCount) % totalColumns
			start := col * columnWidth
			width := columnWidth
			if start+width > w {
				width = w - start
			}
			stddraw.Draw(frame, image.Rect(start, 0, start+width, h), img,
				image.Point{X: start, Y: 0}, stddraw.Src)
		}
		anim.Image = append(anim.Image, frame)
		anim.Delay = append(anim.Delay, delay)
		anim.Disposal = append(anim.Disposal, gif.DisposalNone)
	}

	var out bytes.Buffer
	if err := gif.EncodeAll(&out, anim); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// PNGData 将图片编码为 PNG 字节流。
func PNGData(img image.Image) ([]byte, error) {
	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// RenderPersistenceGIF 生成持久化（视觉暂留）验证码 GIF：绘制一张完整主图后
// 切成竖条散布到各帧。strips 为每帧散布的竖条数量（<=0 时默认 4，可设为 6、8 等）。
// 返回 GIF 字节流与答案。
func RenderPersistenceGIF(strips int) ([]byte, string, error) {
	img, code, err := TextImage("text")
	if err != nil {
		return nil, "", err
	}
	raw, err := GIFData(img, false, strips)
	if err != nil {
		return nil, "", err
	}
	return raw, code, nil
}

// RenderCharacterGIF 复现 AOSSTP8 的 GifCaptcha "character" 模式：生成 4 位
// 数字+大写字母答案，逐帧绘制一个字符（每帧各自带噪声、正弦曲线、随机深色
// 墨色与随机 TTF），字符逐帧“跳入”视野。delayMs 为每个字符的停留时长（毫秒，
// <=0 时默认 1000，可设为 500 等）。返回 GIF 字节流与答案。
func RenderCharacterGIF(delayMs int) ([]byte, string, error) {
	if delayMs <= 0 {
		delayMs = 1000
	}
	delay := delayMs / 10 // GIF 延迟单位为 1/100 秒
	if delay < 1 {
		delay = 1
	}
	r := newRand()
	code := randomString(characterSet, 4)
	chars := []rune(code)
	pal := gifPalette()
	anim := &gif.GIF{LoopCount: 0}

	for frame := 0; frame < len(chars); frame++ {
		frameImg := image.NewNRGBA(image.Rect(0, 0, textImageW, textImageH))
		fillSolid(frameImg, phpBackground)
		ink := color.NRGBA{
			R: uint8(r.Intn(150) + 1),
			G: uint8(r.Intn(150) + 1),
			B: uint8(r.Intn(150) + 1),
			A: 255,
		}
		writeNoise(frameImg, r)
		writeCurve(frameImg, ink, fontSize, r)

		// 仅绘制当前帧对应的字符，其余保持隐藏。
		i := frame
		x := fontSize * (i + 1) * 3 / 2
		y := fontSize + r.Intn(11) + 10
		angle := r.Intn(81) - 40
		drawTTFChar(frameImg, chars[i], fontSize, angle, x, y, ink, r)

		quantised := image.NewPaletted(image.Rect(0, 0, textImageW, textImageH), pal)
		stddraw.Draw(quantised, quantised.Bounds(), frameImg, image.Point{}, stddraw.Src)
		anim.Image = append(anim.Image, quantised)
		anim.Delay = append(anim.Delay, delay) // 每个字符停留 delayMs 毫秒
		anim.Disposal = append(anim.Disposal, gif.DisposalNone)
	}

	var out bytes.Buffer
	if err := gif.EncodeAll(&out, anim); err != nil {
		return nil, "", err
	}
	return out.Bytes(), code, nil
}

// randomTTFFace 从内嵌的拉丁 TTF 字体中随机挑选一个并创建 Face。
func randomTTFFace(size float64) (font.Face, error) {
	entries, err := assetsFS.ReadDir("assets/ttfs")
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".ttf") {
			names = append(names, e.Name())
		}
	}
	if len(names) == 0 {
		return nil, errors.New("captcha: no ttf font files found")
	}
	return loadFontFace("assets/ttfs/"+names[randInt(0, len(names)-1)], size)
}

// drawTTFChar 使用随机内嵌 TTF 绘制单个字符并按角度旋转，仿 think-captcha 的
// imagettftext：x/y 为基线起点。
func drawTTFChar(img *image.NRGBA, ch rune, size, angleDeg, x, y int, col color.NRGBA, r *rand.Rand) {
	face, err := randomTTFFace(float64(size))
	if err != nil {
		return
	}
	drawCharWithFace(img, ch, size, angleDeg, x, y, col, face)
}

// drawCharWithFace 将单个字形栅格化到小画布中（基线位于 y=size），按角度旋转
// 后以 (x, y) 为中心盖章到目标图。
func drawCharWithFace(img *image.NRGBA, ch rune, size, angleDeg, x, y int, col color.NRGBA, face font.Face) {
	canvas := size * 2
	tmp := image.NewNRGBA(image.Rect(0, 0, canvas, canvas))
	d := &font.Drawer{
		Dst:  tmp,
		Src:  image.NewUniform(col),
		Face: face,
		Dot:  fixed.P(0, size),
	}
	d.DrawString(string(ch))

	a := float64(angleDeg) * math.Pi / 180.0
	cosA, sinA := math.Cos(a), math.Sin(a)
	h := canvas / 2
	for gy := 0; gy < canvas; gy++ {
		for gx := 0; gx < canvas; gx++ {
			if tmp.NRGBAAt(gx, gy).A == 0 {
				continue
			}
			dx, dy := float64(gx-h), float64(gy-h)
			rx := int(math.Round(float64(h) + dx*cosA - dy*sinA))
			ry := int(math.Round(float64(h) + dx*sinA + dy*cosA))
			setPixel(img, x-h+rx, y-h+ry, tmp.NRGBAAt(gx, gy))
		}
	}
}

// writeNoise 复现 think-captcha 的 writeNoise：10 组、每组 5 个灰色小字形，
// 位置随机，颜色 RGB(150..225)。
func writeNoise(img *image.NRGBA, r *rand.Rand) {
	const set = "2345678abcdefhijkmnpqrstuvwxyz"
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	for i := 0; i < 10; i++ {
		g := uint8(r.Intn(76) + 150) // 150..225
		col := color.NRGBA{R: g, G: g, B: g, A: 255}
		for j := 0; j < 5; j++ {
			ch := set[r.Intn(len(set))]
			x := r.Intn(w+11) - 10
			y := r.Intn(h+11) - 10
			d := &font.Drawer{
				Dst:  img,
				Src:  image.NewUniform(col),
				Face: basicfont.Face7x13,
				Dot:  fixed.P(x, y+13),
			}
			d.DrawString(string(ch))
		}
	}
}

// writeCurve 复现 think-captcha 的 GifCaptcha::writeCurve：一条正弦波，按
// fontSize/5 的偏移像素对绘制，颜色由调用方指定。
func writeCurve(img *image.NRGBA, col color.NRGBA, size int, r *rand.Rand) {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	A := r.Intn(h/2) + 1   // 振幅 1..h/2
	b := r.Intn(h/2) - h/4 // Y 偏移 -h/4..h/4
	f := r.Intn(h/2) - h/4 // 相位 -h/4..h/4
	T := r.Intn(w*2-h) + h // 周期 h..2w
	omega := 2 * math.Pi / float64(T)
	px2 := r.Intn(w*2/5) + w/2 // 终点 x w/2..0.9w
	step := size / 5
	for px := 0; px <= px2; px++ {
		py := float64(A)*math.Sin(omega*float64(px)+float64(f)) + float64(b) + float64(h)/2
		for i := 1; i <= step; i++ {
			setPixel(img, px+i, int(py)+i, col)
		}
	}
}
