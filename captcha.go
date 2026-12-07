package captcha

import (
	"bytes"
	crand "crypto/rand"
	"encoding/base64"
	"errors"
	"image"
	"image/color"
	stddraw "image/draw"
	"image/jpeg"
	"image/png"
	"math"
	"math/big"
	mrand "math/rand"
	"strconv"
	"strings"

	"golang.org/x/crypto/bcrypt"
	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

// Captcha 验证码实例，对应 think-captcha 的 Captcha 类。
type Captcha struct {
	Config

	// color 验证码字体颜色（随机生成，内部使用）
	color color.NRGBA
}

// New 创建一个使用默认配置的验证码实例。
func New() *Captcha {
	return &Captcha{Config: DefaultConfig()}
}

// Generate 生成验证码内容及其 BCrypt 校验值。
// 返回的 value 为展示在图片中的明文，key 为需要保存到会话中、用于后续校验的哈希值。
func (c *Captcha) Generate() (value, key string, err error) {
	var bag string

	if c.Math {
		c.UseZh = false
		c.Length = 5

		x := cryptoInt(10, 30)
		y := cryptoInt(1, 9)
		bag = strconv.Itoa(x) + " + " + strconv.Itoa(y) + " = "
		key = strconv.Itoa(x + y)
	} else {
		var chars []rune
		if c.UseZh {
			chars = []rune(c.zhSet())
		} else {
			chars = []rune(c.codeSet())
		}

		var sb strings.Builder
		for i := 0; i < c.Length; i++ {
			sb.WriteRune(chars[cryptoInt(0, len(chars)-1)])
		}
		bag = sb.String()
		key = strings.ToLower(bag)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(key), 10)
	if err != nil {
		return "", "", err
	}

	return bag, string(hash), nil
}

// Check 校验用户输入的验证码是否正确。
// code 为用户输入，key 为 Generate 返回的哈希值。
func (c *Captcha) Check(code, key string) bool {
	if key == "" {
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(key), []byte(strings.ToLower(code))) == nil
}

// Create 根据给定的验证码内容绘制图片，返回 PNG 字节流。
func (c *Captcha) Create(value string) ([]byte, error) {
	img, err := c.render(value)
	if err != nil {
		return nil, err
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// CreateAPI 根据给定的验证码内容绘制图片，返回 base64 data URI。
func (c *Captcha) CreateAPI(value string) (string, error) {
	data, err := c.Create(value)
	if err != nil {
		return "", err
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(data), nil
}

// render 绘制验证码图片。
func (c *Captcha) render(value string) (*image.NRGBA, error) {
	// 计算图片尺寸
	if c.ImageW == 0 {
		c.ImageW = int(float64(c.Length)*float64(c.FontSize)*1.5 + float64(c.Length)*float64(c.FontSize)/2)
	}
	if c.ImageH == 0 {
		c.ImageH = int(float64(c.FontSize) * 2.5)
	}

	img := image.NewNRGBA(image.Rect(0, 0, c.ImageW, c.ImageH))

	// 设置背景色
	bg := color.NRGBA{R: 243, G: 251, B: 254, A: 255}
	if len(c.Bg) >= 3 {
		bg.R = uint8(c.Bg[0])
		bg.G = uint8(c.Bg[1])
		bg.B = uint8(c.Bg[2])
	}
	if a := 255 - c.Alpha*2; a >= 0 {
		bg.A = uint8(a)
	} else {
		bg.A = 0
	}
	stddraw.Draw(img, img.Bounds(), image.NewUniform(bg), image.Point{}, stddraw.Src)

	// 验证码字体随机颜色
	c.color = color.NRGBA{
		R: uint8(randInt(1, 150)),
		G: uint8(randInt(1, 150)),
		B: uint8(randInt(1, 150)),
		A: 255,
	}

	// 加载字体
	face, err := c.loadFace()
	if err != nil {
		return nil, err
	}

	// 添加干扰项：背景图 -> 混淆曲线 -> 杂点
	if c.UseImgBg {
		if err := c.background(img); err != nil {
			return nil, err
		}
	}
	if c.UseCurve {
		c.writeCurve(img)
	}
	if c.UseNoise {
		c.writeNoise(img)
	}

	// 绘制验证码文字
	c.drawText(img, []rune(value), face)

	return img, nil
}

// drawText 逐字符绘制验证码文字。
func (c *Captcha) drawText(img *image.NRGBA, text []rune, face font.Face) {
	mult := 1.5
	if c.Math {
		mult = 1
	}

	for i, ch := range text {
		x := int(float64(c.FontSize) * float64(i+1) * mult)
		y := c.FontSize + randInt(10, 20)
		angle := 0
		if !c.Math {
			angle = randInt(-40, 40)
		}
		c.drawChar(img, ch, x, y, float64(angle), face)
	}
}

// drawChar 以指定的角度绘制单个字符。
func (c *Captcha) drawChar(dst *image.NRGBA, ch rune, x, y int, angle float64, face font.Face) {
	m := face.Metrics()
	ascent := m.Ascent.Ceil()
	descent := m.Descent.Ceil()
	adv := font.MeasureString(face, string(ch)).Ceil()
	if adv <= 0 {
		adv = c.FontSize
	}

	pad := c.FontSize
	tw := adv + pad*2
	th := ascent + descent + pad*2

	tmp := image.NewNRGBA(image.Rect(0, 0, tw, th))
	d := &font.Drawer{
		Dst:  tmp,
		Src:  image.NewUniform(c.color),
		Face: face,
		Dot:  fixed.P(pad, pad+ascent),
	}
	d.DrawString(string(ch))

	if angle != 0 {
		tmp = rotateAround(tmp, float64(pad), float64(pad+ascent), angle*math.Pi/180)
	}

	ox := x - pad
	oy := y - (pad + ascent)
	stddraw.Draw(dst, dst.Bounds().Add(image.Pt(ox, oy)), tmp, image.Point{}, stddraw.Over)
}

// writeCurve 画一条由两条正弦函数曲线构成的干扰线。
func (c *Captcha) writeCurve(img *image.NRGBA) {
	px := 0
	py := 0.0
	H := float64(c.ImageH)
	W := float64(c.ImageW)

	A := float64(randInt(1, int(H/2)))          // 振幅
	b := float64(randInt(int(-H/4), int(H/4)))  // Y 轴方向偏移量
	f := float64(randInt(int(-H/4), int(H/4)))  // X 轴方向偏移量
	T := float64(randInt(c.ImageH, c.ImageW*2)) // 周期
	w := (2 * math.Pi) / T

	drawSeg := func(from, to int) {
		for px = from; px <= to; px++ {
			if w != 0 {
				py = A*math.Sin(w*float64(px)+f) + b + H/2
				for i := c.FontSize / 5; i > 0; i-- {
					img.Set(px+i, int(py)+i, c.color)
				}
			}
		}
	}

	// 曲线前部分
	px1 := 0
	px2 := randInt(int(W/2), int(W*0.8))
	drawSeg(px1, px2)

	// 曲线后部分
	A = float64(randInt(1, int(H/2)))
	f = float64(randInt(int(-H/4), int(H/4)))
	T = float64(randInt(c.ImageH, c.ImageW*2))
	w = (2 * math.Pi) / T
	b = py - A*math.Sin(w*float64(px)+f) - H/2
	px1 = px2
	px2 = c.ImageW
	drawSeg(px1, px2)
}

// writeNoise 往图片上写不同颜色的小字符作为杂点。
func (c *Captcha) writeNoise(img *image.NRGBA) {
	codeSet := "2345678abcdefhijkmnpqrstuvwxyz"
	for i := 0; i < 10; i++ {
		noiseColor := color.NRGBA{
			R: uint8(randInt(150, 225)),
			G: uint8(randInt(150, 225)),
			B: uint8(randInt(150, 225)),
			A: 255,
		}
		d := &font.Drawer{
			Dst:  img,
			Src:  image.NewUniform(noiseColor),
			Face: basicfont.Face7x13,
		}
		for j := 0; j < 5; j++ {
			d.Dot = fixed.P(randInt(-10, c.ImageW), randInt(-10, c.ImageH)+11)
			d.DrawString(string(codeSet[randInt(0, 29)]))
		}
	}
}

// background 绘制背景图片，并缩放至验证码图片大小。
func (c *Captcha) background(img *image.NRGBA) error {
	entries, err := assetsFS.ReadDir("assets/bgs")
	if err != nil {
		return err
	}

	var names []string
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".jpg") {
			names = append(names, e.Name())
		}
	}
	if len(names) == 0 {
		return nil
	}

	data, err := assetsFS.ReadFile("assets/bgs/" + names[randInt(0, len(names)-1)])
	if err != nil {
		return err
	}

	bg, err := jpeg.Decode(bytes.NewReader(data))
	if err != nil {
		return err
	}

	scaled := image.NewNRGBA(image.Rect(0, 0, c.ImageW, c.ImageH))
	xdraw.CatmullRom.Scale(scaled, scaled.Bounds(), bg, bg.Bounds(), xdraw.Over, nil)
	stddraw.Draw(img, img.Bounds(), scaled, image.Point{}, stddraw.Over)
	return nil
}

// loadFace 加载字体，未指定字体时随机选取。
func (c *Captcha) loadFace() (font.Face, error) {
	dir := "assets/ttfs"
	if c.UseZh {
		dir = "assets/zhttfs"
	}

	name := c.Fontttf
	if name == "" {
		entries, err := assetsFS.ReadDir(dir)
		if err != nil {
			return nil, err
		}
		var names []string
		for _, e := range entries {
			n := e.Name()
			if strings.HasSuffix(n, ".ttf") || strings.HasSuffix(n, ".otf") {
				names = append(names, n)
			}
		}
		if len(names) == 0 {
			return nil, errors.New("captcha: no font files found in " + dir)
		}
		name = names[randInt(0, len(names)-1)]
	}

	data, err := assetsFS.ReadFile(dir + "/" + name)
	if err != nil {
		return nil, err
	}

	f, err := opentype.Parse(data)
	if err != nil {
		return nil, err
	}

	return opentype.NewFace(f, &opentype.FaceOptions{
		Size:    float64(c.FontSize),
		DPI:     72,
		Hinting: font.HintingFull,
	})
}

// codeSet 返回验证码字符集合，为空时使用默认集合。
func (c *Captcha) codeSet() string {
	if c.CodeSet != "" {
		return c.CodeSet
	}
	return defaultCodeSet
}

// zhSet 返回中文验证码字符串，为空时使用默认字符串。
func (c *Captcha) zhSet() string {
	if c.ZhSet != "" {
		return c.ZhSet
	}
	return zhSet
}

// rotateAround 将图片绕指定锚点旋转 rad 弧度（最近邻采样）。
func rotateAround(src *image.NRGBA, px, py, rad float64) *image.NRGBA {
	b := src.Bounds()
	dst := image.NewNRGBA(b)
	cos := math.Cos(rad)
	sin := math.Sin(rad)

	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			dx := float64(x) - px
			dy := float64(y) - py
			sx := cos*dx + sin*dy + px
			sy := -sin*dx + cos*dy + py
			if sx >= float64(b.Min.X) && sx <= float64(b.Max.X-1) &&
				sy >= float64(b.Min.Y) && sy <= float64(b.Max.Y-1) {
				dst.SetNRGBA(x, y, src.NRGBAAt(int(sx), int(sy)))
			}
		}
	}
	return dst
}

// randInt 返回 [min, max] 区间内的随机整数（用于图像干扰项）。
func randInt(min, max int) int {
	if max <= min {
		return min
	}
	return min + mrand.Intn(max-min+1)
}

// cryptoInt 返回 [min, max] 区间内的密码学安全随机整数（用于验证码内容）。
func cryptoInt(min, max int) int {
	if max <= min {
		return min
	}
	n, err := crand.Int(crand.Reader, big.NewInt(int64(max-min+1)))
	if err != nil {
		return min
	}
	return min + int(n.Int64())
}
