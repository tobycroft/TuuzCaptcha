package captcha

import (
	"bytes"
	crand "crypto/rand"
	"encoding/base64"
	"errors"
	"image"
	"image/color"
	stddraw "image/draw"
	"image/gif"
	"image/jpeg"
	"image/png"
	"math"
	"math/big"
	mrand "math/rand"
	"strconv"
	"strings"
	"time"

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
		// 随机生成加法或减法算式；减法时保证被减数不小于减数，结果非负。
		if cryptoInt(0, 1) == 0 {
			bag = strconv.Itoa(x) + " + " + strconv.Itoa(y) + " = "
			key = strconv.Itoa(x + y)
		} else {
			if x < y {
				x, y = y, x
			}
			bag = strconv.Itoa(x) + " - " + strconv.Itoa(y) + " = "
			key = strconv.Itoa(x - y)
		}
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

// Create 根据给定的验证码内容绘制图片。
// 默认返回 PNG 字节流；当 Dynamic 为 true 时返回 GIF 动画字节流。
func (c *Captcha) Create(value string) ([]byte, error) {
	if c.Dynamic {
		return c.createDynamic(value)
	}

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
	if c.Dynamic {
		data, err := c.createDynamic(value)
		if err != nil {
			return "", err
		}
		return "data:image/gif;base64," + base64.StdEncoding.EncodeToString(data), nil
	}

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
		angle := randInt(-12, 12)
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

// loadFaceAt 加载指定字号的字体，用于动态验证码按画布高度自适应放大文字。
func (c *Captcha) loadFaceAt(size float64) (font.Face, error) {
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
		Size:    size,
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

// imageSize 根据字符数计算验证码图片尺寸。
func (c *Captcha) imageSize(n int) (int, int) {
	w := c.ImageW
	if w == 0 {
		if c.Dynamic {
			// 心理视觉密码的文字是时间积分还原的浅灰笔画，需要更大的字号与更宽松的
			// 字间距才能清晰辨认，同时避免字符粘连导致单帧截图轻易暴露字形。
			w = int(float64(n)*float64(c.FontSize)*2.3 + float64(n)*float64(c.FontSize)/2)
		} else {
			w = int(float64(n)*float64(c.FontSize)*1.5 + float64(n)*float64(c.FontSize)/2)
		}
	}
	h := c.ImageH
	if h == 0 {
		if c.Dynamic {
			h = int(float64(c.FontSize) * 2.6)
		} else {
			h = int(float64(c.FontSize) * 2.5)
		}
	}
	return w, h
}

// frameCount 返回时间积分帧数。
func (c *Captcha) frameCount() int {
	if c.Frames > 0 {
		return c.Frames
	}
	return 8
}

// fps 返回动画帧率。
func (c *Captcha) fps() int {
	if c.Fps > 0 {
		return c.Fps
	}
	return 40
}

// shareCount 返回每个文字像素应出现的帧数 k。
// Visibility 在 (0,1] 时按比例计算；否则（默认 0）采用平衡模式：让每帧露出约
// 1/4 的文字像素（单帧截图仍是散乱点、无法辨认），同时时间积分后获得足够对比度
// 的清晰文字。k 始终小于 n，保证没有任何一帧能完整显示文字。
func (c *Captcha) shareCount(n int) int {
	if c.Visibility > 0 && c.Visibility <= 1 {
		k := int(math.Round(c.Visibility * float64(n)))
		if k < 1 {
			k = 1
		}
		if k > n {
			k = n
		}
		return k
	}
	// 平衡模式：让每个文字像素在约 1/4 的帧中出现，单帧截图只剩稀疏散乱点、
	// 无法拼出字形，同时时间积分后获得足够对比度的清晰文字。
	k := int(math.Round(float64(n) * 0.25))
	if k < 1 {
		k = 1
	}
	if k > n-1 {
		k = n - 1
	}
	return k
}

// createDynamic 生成心理视觉密码（时间积分）验证码的 GIF 字节流。
func (c *Captcha) createDynamic(value string) ([]byte, error) {
	frames, err := c.DynamicFrames(value)
	if err != nil {
		return nil, err
	}
	return encodeGIF(frames, c.fps())
}

// DynamicFrames 将验证码内容拆分为多个时间帧（份额）。
//
// 每一帧单独看都只是残缺的文字 + 噪声，无法被单帧 OCR 识别；
// 只有把若干帧在时间上叠加（积分）后，文字才会完整显现。
func (c *Captcha) DynamicFrames(value string) ([]*image.Gray, error) {
	_, frames, err := c.DynamicShares(value)
	return frames, err
}

// DynamicShares 返回验证码文字掩码图与拆分后的时间帧份额。
// 掩码与帧来自同一次字体渲染，便于验证「时间积分还原文字」这一特性。
func (c *Captcha) DynamicShares(value string) (*image.Gray, []*image.Gray, error) {
	mask, err := c.renderTextMask(value)
	if err != nil {
		return nil, nil, err
	}
	return mask, c.buildShares(mask), nil
}

// renderTextMask 将验证码内容绘制为一张黑白掩码图（文字为黑、背景为白）。
func (c *Captcha) renderTextMask(value string) (*image.Gray, error) {
	runes := []rune(value)
	w, h := c.imageSize(len(runes))
	mask := image.NewGray(image.Rect(0, 0, w, h))
	stddraw.Draw(mask, mask.Bounds(), image.NewUniform(color.White), image.Point{}, stddraw.Src)

	// 心理视觉密码默认放大字号以填满画布高度（字号约为画布高度的 82%），
	// 提升时间积分后浅灰文字的可读性；不小于用户显式设置的 FontSize，
	// 并根据画布宽度自动收缩避免溢出。
	size := float64(c.FontSize)
	if c.Dynamic {
		if target := float64(h) * 0.82; target > size {
			size = target
		}
	}

	face, err := c.loadFaceAt(size)
	if err != nil {
		return nil, err
	}

	// 字间距取字号的约 0.7 倍，避免字符粘连成一团，使单帧截图难以拼出字形。
	gap := int(size * 0.5)
	measure := func() int {
		total := -gap
		for _, r := range runes {
			total += font.MeasureString(face, string(r)).Ceil() + gap
		}
		return total
	}
	total := measure()
	if c.Dynamic && total > int(float64(w)*0.92) && size > float64(c.FontSize) {
		size = float64(c.FontSize) + float64(size-float64(c.FontSize))*float64(int(float64(w)*0.92))/float64(total)
		if size < float64(c.FontSize) {
			size = float64(c.FontSize)
		}
		face, err = c.loadFaceAt(size)
		if err != nil {
			return nil, err
		}
		gap = int(size * 0.7)
		total = measure()
	}

	ascent := face.Metrics().Ascent.Ceil()
	x := (w - total) / 2
	y := (h + ascent) / 2

	d := &font.Drawer{
		Dst:  mask,
		Src:  image.NewUniform(color.Gray{Y: 0}),
		Face: face,
	}
	for _, r := range runes {
		d.Dot = fixed.P(x, y)
		d.DrawString(string(r))
		x += font.MeasureString(face, string(r)).Ceil() + gap
	}

	// 对文字施加波形扭曲：所有帧共享同一形变，单帧截图更难还原字形，
	// 时间积分后呈现扭曲但仍可读的文字，进一步提升对抗 OCR 与截图的能力。
	if c.UseDistort {
		mask = distortWave(mask)
	}
	return mask, nil
}

// buildShares 依据掩码图构建 N 帧时间份额，并加入随机噪声。
//
// 每个文字像素被分配到 k 帧中显示：默认（Visibility<=0）k≈N/4，单帧截图只露出约
// 1/4 的文字像素且随机散布，无法被单帧辨认；动画播放时人眼通过视觉暂留叠加各帧
// 还原出足够对比度的清晰文字。手动调大 Visibility 可提高单帧像素占比（更亮），
// 但会降低单帧隐蔽性。
func (c *Captcha) buildShares(mask *image.Gray) []*image.Gray {
	n := c.frameCount()
	b := mask.Bounds()
	w, h := b.Dx(), b.Dy()

	k := c.shareCount(n)

	// 每个文字像素分配一个随机相位，保证其在恰好 k 帧中可见。
	rng := mrand.New(mrand.NewSource(time.Now().UnixNano()))
	phase := make([][]int, h)
	for y := range phase {
		phase[y] = make([]int, w)
		for x := range phase[y] {
			phase[y][x] = rng.Intn(n)
		}
	}

	// 单帧位置抖动半径：每帧露出的文字像素不画在精确笔画坐标，而是画到附近
	// 随机偏移处，打碎单帧的笔画连续性，使人眼无法从单帧截图"连点成字"。
	// 由于各帧抖动方向随机、均值为零，时间积分后文字仍会汇聚回原位置，保持可读。
	jitterR := 2
	frames := make([]*image.Gray, n)
	for t := 0; t < n; t++ {
		fr := image.NewGray(b)
		stddraw.Draw(fr, b, image.NewUniform(color.White), image.Point{}, stddraw.Src)
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				if mask.GrayAt(x, y).Y < 128 && (phase[y][x]+t)%n < k {
					nx := x + rng.Intn(2*jitterR+1) - jitterR
					ny := y + rng.Intn(2*jitterR+1) - jitterR
					if nx >= 0 && nx < w && ny >= 0 && ny < h {
						fr.SetGray(nx, ny, color.Gray{Y: 0})
					}
				}
			}
		}
		frames[t] = fr
	}

	// 每帧叠加随机噪声点，使单帧更难辨认；噪声随时间积分会平均掉。
	if c.UseNoise {
		noisePerFrame := w * h / 14
		for t := 0; t < n; t++ {
			for i := 0; i < noisePerFrame; i++ {
				frames[t].SetGray(rng.Intn(w), rng.Intn(h), color.Gray{Y: 0})
			}
		}
	}
	return frames
}

// distortWave 对灰度图施加正交方向的正弦波形扭曲，用于破坏字形的规则结构。
// 采用反向映射 + 双线性采样，保证形变连续、不产生空洞。
func distortWave(src *image.Gray) *image.Gray {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	dst := image.NewGray(b)

	ampX := 2.5 + randFloat(3.0)                // 水平位移振幅 2.5~5.5 px
	lenX := float64(h) * (0.6 + randFloat(0.7)) // 水平波波长（沿 Y 变化）
	phaseX := randFloat(2 * math.Pi)
	ampY := 2.5 + randFloat(3.0)                // 垂直位移振幅 2.5~5.5 px
	lenY := float64(w) * (0.5 + randFloat(0.6)) // 垂直波波长（沿 X 变化）
	phaseY := randFloat(2 * math.Pi)

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			sx := float64(x) - ampX*math.Sin(2*math.Pi*float64(y)/lenX+phaseX)
			sy := float64(y) - ampY*math.Cos(2*math.Pi*float64(x)/lenY+phaseY)
			dst.SetGray(x, y, color.Gray{Y: sampleGrayBilinear(src, sx, sy)})
		}
	}
	return dst
}

// sampleGrayBilinear 在浮点坐标处对灰度图做双线性采样，越界钳制到边界。
func sampleGrayBilinear(src *image.Gray, fx, fy float64) uint8 {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if fx < 0 {
		fx = 0
	}
	if fy < 0 {
		fy = 0
	}
	if fx > float64(w-1) {
		fx = float64(w - 1)
	}
	if fy > float64(h-1) {
		fy = float64(h - 1)
	}
	x0 := int(fx)
	y0 := int(fy)
	x1 := x0 + 1
	y1 := y0 + 1
	if x1 >= w {
		x1 = w - 1
	}
	if y1 >= h {
		y1 = h - 1
	}
	dx := fx - float64(x0)
	dy := fy - float64(y0)
	v00 := float64(src.GrayAt(b.Min.X+x0, b.Min.Y+y0).Y)
	v10 := float64(src.GrayAt(b.Min.X+x1, b.Min.Y+y0).Y)
	v01 := float64(src.GrayAt(b.Min.X+x0, b.Min.Y+y1).Y)
	v11 := float64(src.GrayAt(b.Min.X+x1, b.Min.Y+y1).Y)
	v := v00*(1-dx)*(1-dy) + v10*dx*(1-dy) + v01*(1-dx)*dy + v11*dx*dy
	return uint8(v + 0.5)
}

// randFloat 返回 [0, max) 区间内的随机浮点数（用于图像变形参数）。
func randFloat(max float64) float64 {
	return mrand.Float64() * max
}

// encodeGIF 将时间帧编码为循环播放的 GIF 动画。
func encodeGIF(frames []*image.Gray, fps int) ([]byte, error) {
	delay := 100 / fps
	if delay < 1 {
		delay = 1
	}

	g := &gif.GIF{LoopCount: 0}
	for _, fr := range frames {
		g.Image = append(g.Image, toPaletted(fr))
		g.Delay = append(g.Delay, delay)
	}

	var buf bytes.Buffer
	if err := gif.EncodeAll(&buf, g); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// toPaletted 将灰度图量化为黑/白双色调色板图像。
func toPaletted(g *image.Gray) *image.Paletted {
	pal := color.Palette{color.Gray{Y: 255}, color.Gray{Y: 0}}
	p := image.NewPaletted(g.Bounds(), pal)
	for y := g.Bounds().Min.Y; y < g.Bounds().Max.Y; y++ {
		for x := g.Bounds().Min.X; x < g.Bounds().Max.X; x++ {
			if g.GrayAt(x, y).Y < 128 {
				p.SetColorIndex(x, y, 1)
			} else {
				p.SetColorIndex(x, y, 0)
			}
		}
	}
	return p
}

// Integrate 对多个时间帧做时间积分（取平均），还原出可读的验证码灰度图。
func Integrate(frames []*image.Gray) *image.Gray {
	if len(frames) == 0 {
		return nil
	}
	b := frames[0].Bounds()
	out := image.NewGray(b)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			sum := 0
			for _, fr := range frames {
				sum += int(fr.GrayAt(x, y).Y)
			}
			out.SetGray(x, y, color.Gray{Y: uint8(sum / len(frames))})
		}
	}
	return out
}

// IntegrateGIF 解码 GIF 动画并对其所有帧做时间积分，返回还原的灰度图。
func IntegrateGIF(data []byte) (*image.Gray, error) {
	g, err := gif.DecodeAll(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}

	frames := make([]*image.Gray, len(g.Image))
	for i, p := range g.Image {
		fr := image.NewGray(p.Bounds())
		stddraw.Draw(fr, fr.Bounds(), p, image.Point{}, stddraw.Src)
		frames[i] = fr
	}
	return Integrate(frames), nil
}
