package captcha

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/gif"
	"image/png"
	"strconv"
	"strings"
	"testing"
)

// countDark 统计灰度值小于 128 的像素数量。
func countDark(img image.Image) int {
	b := img.Bounds()
	n := 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, _ := img.At(x, y).RGBA()
			if (int(r>>8)+int(g>>8)+int(bl>>8))/3 < 128 {
				n++
			}
		}
	}
	return n
}

// isDark 判断像素是否为深色（灰度 < 128）。
func isDark(img image.Image, x, y int) bool {
	r, g, bl, _ := img.At(x, y).RGBA()
	return (int(r>>8)+int(g>>8)+int(bl>>8))/3 < 128
}

// countTextRevealed 统计掩码中的文字像素在目标图中显示为深色的数量。
func countTextRevealed(mask, img image.Image) int {
	b := mask.Bounds()
	n := 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if isDark(mask, x, y) && isDark(img, x, y) {
				n++
			}
		}
	}
	return n
}

// grayAt 返回像素的灰度值（0~255）。
func grayAt(img image.Image, x, y int) int {
	r, g, b, _ := img.At(x, y).RGBA()
	return (int(r>>8) + int(g>>8) + int(b>>8)) / 3
}

// countBelowThr 统计灰度值小于 thr 的像素数量。
func countBelowThr(img image.Image, thr int) int {
	b := img.Bounds()
	n := 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if grayAt(img, x, y) < thr {
				n++
			}
		}
	}
	return n
}

// countTextRevealedThr 统计掩码中的文字像素在目标图中灰度小于 thr 的数量。
func countTextRevealedThr(mask, img image.Image, thr int) int {
	b := mask.Bounds()
	n := 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if grayAt(mask, x, y) < 128 && grayAt(img, x, y) < thr {
				n++
			}
		}
	}
	return n
}

// countTextRecovered 以邻域容忍方式统计文字还原度：每个 mask 文字像素只要其
// radius 邻域内存在灰度小于 thr 的像素，即视为已还原。这匹配人眼感知——时间
// 积分后文字因位置抖动会略微扩散，但只要邻域够深就能读出。
func countTextRecovered(mask, img image.Image, thr, radius int) int {
	b := mask.Bounds()
	n := 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if grayAt(mask, x, y) >= 128 {
				continue
			}
			recovered := false
			for dy := -radius; dy <= radius && !recovered; dy++ {
				for dx := -radius; dx <= radius; dx++ {
					if grayAt(img, x+dx, y+dy) < thr {
						recovered = true
						break
					}
				}
			}
			if recovered {
				n++
			}
		}
	}
	return n
}

func TestGenerateAndCheck(t *testing.T) {
	c := New()

	value, key, err := c.Generate()
	if err != nil {
		t.Fatalf("Generate error: %v", err)
	}
	if value == "" || key == "" {
		t.Fatal("empty value or key")
	}

	if !c.Check(value, key) {
		t.Fatal("correct code should pass")
	}
	if c.Check("wrong", key) {
		t.Fatal("wrong code should not pass")
	}
}

func TestCheckCaseInsensitive(t *testing.T) {
	c := New()
	c.CodeSet = "abc"

	value, key, err := c.Generate()
	if err != nil {
		t.Fatal(err)
	}

	upper := ""
	for _, r := range value {
		if r >= 'a' && r <= 'z' {
			r -= 32
		}
		upper += string(r)
	}

	if !c.Check(upper, key) {
		t.Fatal("check should be case-insensitive")
	}
}

func TestCreatePNG(t *testing.T) {
	c := New()

	value, _, err := c.Generate()
	if err != nil {
		t.Fatal(err)
	}

	data, err := c.Create(value)
	if err != nil {
		t.Fatalf("Create error: %v", err)
	}

	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("invalid png: %v", err)
	}
	if img.Bounds().Dx() <= 0 || img.Bounds().Dy() <= 0 {
		t.Fatal("invalid image size")
	}
}

func TestCreateMath(t *testing.T) {
	c := New()
	c.Math = true

	value, _, err := c.Generate()
	if err != nil {
		t.Fatal(err)
	}

	if _, err := c.Create(value); err != nil {
		t.Fatalf("Create math error: %v", err)
	}
}

// TestMathAddAndSub 验证算术验证码会随机生成加法与减法算式，
// 减法结果非负，且答案能通过 Check 校验。
func TestMathAddAndSub(t *testing.T) {
	c := New()
	c.Math = true

	hasAdd, hasSub := false, false
	for i := 0; i < 60; i++ {
		value, key, err := c.Generate()
		if err != nil {
			t.Fatal(err)
		}

		var a, b int
		var op string
		if _, err := fmt.Sscanf(value, "%d %s %d = ", &a, &op, &b); err != nil {
			t.Fatalf("parse math value %q: %v", value, err)
		}

		var answer string
		switch op {
		case "+":
			hasAdd = true
			answer = strconv.Itoa(a + b)
		case "-":
			hasSub = true
			if a < b {
				t.Fatalf("subtraction yields negative result: %q", value)
			}
			answer = strconv.Itoa(a - b)
		default:
			t.Fatalf("unexpected operator %q in %q", op, value)
		}

		if !c.Check(answer, key) {
			t.Fatalf("Check failed for value %q answer %q", value, answer)
		}
	}
	if !hasAdd || !hasSub {
		t.Fatalf("expected both add and sub over 60 runs, hasAdd=%v hasSub=%v", hasAdd, hasSub)
	}
}

func TestCreateZh(t *testing.T) {
	c := New()
	c.UseZh = true

	value, _, err := c.Generate()
	if err != nil {
		t.Fatal(err)
	}

	if _, err := c.Create(value); err != nil {
		t.Fatalf("Create zh error: %v", err)
	}
}

func TestCreateAPI(t *testing.T) {
	c := New()

	value, _, err := c.Generate()
	if err != nil {
		t.Fatal(err)
	}

	img, err := c.CreateAPI(value)
	if err != nil {
		t.Fatal(err)
	}
	if len(img) == 0 || img[:22] != "data:image/png;base64," {
		t.Fatal("invalid data uri")
	}
}

func TestCreateWithImgBg(t *testing.T) {
	c := New()
	c.UseImgBg = true

	value, _, err := c.Generate()
	if err != nil {
		t.Fatal(err)
	}

	if _, err := c.Create(value); err != nil {
		t.Fatalf("Create with background error: %v", err)
	}
}

func TestDynamicFramesAndIntegrate(t *testing.T) {
	c := New()
	c.Dynamic = true

	value, _, err := c.Generate()
	if err != nil {
		t.Fatal(err)
	}

	mask, frames, err := c.DynamicShares(value)
	if err != nil {
		t.Fatal(err)
	}
	if len(frames) != 8 {
		t.Fatalf("expected 8 frames, got %d", len(frames))
	}

	textPixels := countDark(mask)
	if textPixels == 0 {
		t.Fatal("text mask is empty")
	}

	// 单帧应只露出少量文字像素（单帧截图无法辨认）
	for i, fr := range frames {
		revealed := countTextRevealed(mask, fr)
		ratio := float64(revealed) / float64(textPixels)
		if ratio > 0.4 {
			t.Fatalf("frame %d reveals too much text: %.2f", i, ratio)
		}
	}

	// 时间积分后应还原几乎全部文字像素，且文字足够深（灰度 < 200）以保证可读性
	integrated := Integrate(frames)
	if integrated == nil {
		t.Fatal("integrated image is nil")
	}
	recovered := countTextRecovered(mask, integrated, 200, 2)
	ratio := float64(recovered) / float64(textPixels)
	if ratio < 0.95 {
		t.Fatalf("temporal integration recovered only %.2f of text", ratio)
	}
}

// TestDynamicSingleFrameInvisible 验证默认配置下单帧截图不可见、动画可还原，
// 且调高 Visibility 会使单帧露出更多文字（行为可调）。
func TestDynamicSingleFrameInvisible(t *testing.T) {
	recovery := func(c *Captcha) (float64, float64) {
		value, _, _ := c.Generate()
		mask, frames, _ := c.DynamicShares(value)
		total := countDark(mask)
		maxRatio := 0.0
		for _, fr := range frames {
			r := float64(countTextRevealed(mask, fr)) / float64(total)
			if r > maxRatio {
				maxRatio = r
			}
		}
		rec := float64(countTextRevealedThr(mask, Integrate(frames), 200)) / float64(total)
		return maxRatio, rec
	}

	secure := New()
	secure.Dynamic = true
	maxRatio, rec := recovery(secure)
	if maxRatio > 0.4 {
		t.Fatalf("default single frame reveals too much text: %.2f", maxRatio)
	}
	// 默认平衡模式：单帧不可见，但积分后文字足够深（灰度<200）以清晰可读
	if rec < 0.95 {
		t.Fatalf("default integration recovered only %.2f of text", rec)
	}

	bright := New()
	bright.Dynamic = true
	bright.Visibility = 0.9
	maxRatio2, _ := recovery(bright)
	if maxRatio2 < 0.7 {
		t.Fatalf("high visibility should reveal most text per frame, got %.2f", maxRatio2)
	}
}

func TestCreateDynamicGIF(t *testing.T) {
	c := New()
	c.Dynamic = true

	value, _, err := c.Generate()
	if err != nil {
		t.Fatal(err)
	}

	data, err := c.Create(value)
	if err != nil {
		t.Fatal(err)
	}

	g, err := gif.DecodeAll(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("invalid gif: %v", err)
	}
	if len(g.Image) != 8 {
		t.Fatalf("expected 8 gif frames, got %d", len(g.Image))
	}

	integrated, err := IntegrateGIF(data)
	if err != nil {
		t.Fatal(err)
	}
	// 积分后文字应足够深（灰度<200），证明动画播放时清晰可读
	if countBelowThr(integrated, 200) == 0 {
		t.Fatal("integrated gif has no readable text")
	}
}

func TestCreateDynamicAPI(t *testing.T) {
	c := New()
	c.Dynamic = true

	value, _, err := c.Generate()
	if err != nil {
		t.Fatal(err)
	}

	img, err := c.CreateAPI(value)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(img, "data:image/gif;base64,") {
		t.Fatal("invalid dynamic data uri")
	}
}

func TestClickSimpleAndCheck(t *testing.T) {
	result, key, err := ClickSimple()
	if err != nil {
		t.Fatalf("ClickSimple error: %v", err)
	}
	if result.Bg == "" || result.Tip == "" || result.TargetsCount < 1 {
		t.Fatal("invalid click result")
	}
	if !strings.HasPrefix(result.Bg, "data:image/png;base64,") {
		t.Fatal("invalid click bg data uri")
	}
	if key == "" {
		t.Fatal("empty click key")
	}

	var targets []ClickTarget
	if err := json.Unmarshal([]byte(key), &targets); err != nil {
		t.Fatalf("unmarshal click key: %v", err)
	}
	if len(targets) != result.TargetsCount {
		t.Fatal("target count mismatch")
	}

	clicks := make([]ClickAnswer, len(targets))
	for i, tg := range targets {
		clicks[i] = ClickAnswer{X: tg.X, Y: tg.Y}
	}
	if !CheckClick(clicks, key) {
		t.Fatal("correct clicks should pass")
	}
	if CheckClick([]ClickAnswer{{X: 0, Y: 0}}, key) {
		t.Fatal("wrong clicks should not pass")
	}
}

func TestSlideSimpleAndCheck(t *testing.T) {
	result, key, err := SlideSimple()
	if err != nil {
		t.Fatalf("SlideSimple error: %v", err)
	}
	if result.Bg == "" || result.Block == "" {
		t.Fatal("invalid slide result")
	}
	if !strings.HasPrefix(result.Block, "data:image/png;base64,") {
		t.Fatal("invalid slide block data uri")
	}
	if key == "" {
		t.Fatal("empty slide key")
	}

	var answer int
	if _, err := fmt.Sscan(key, &answer); err != nil {
		t.Fatalf("parse slide key: %v", err)
	}
	if !CheckSlide(answer, key) {
		t.Fatal("correct slide should pass")
	}
	if CheckSlide(answer+10, key) {
		t.Fatal("wrong slide should not pass")
	}
}

func TestTextSimpleAndGifSimple(t *testing.T) {
	uri, key, err := TextSimple("number")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(uri, "data:image/png;base64,") || key == "" {
		t.Fatal("invalid text simple result")
	}

	gifURI, gifKey, err := GifSimple("text", false, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(gifURI, "data:image/gif;base64,") || gifKey == "" {
		t.Fatal("invalid gif simple result")
	}

	// 自定义竖条数量与逐帧字符停留时长均应正常生成
	if _, _, err := GifAdvance("number", true, 8); err != nil {
		t.Fatal(err)
	}
	if _, _, err := GifCharacterSimple(500); err != nil {
		t.Fatal(err)
	}
	if _, _, err := GifCharacterAdvance(1000); err != nil {
		t.Fatal(err)
	}

	advImg, code, err := TextAdvance("number")
	if err != nil {
		t.Fatal(err)
	}
	if advImg == nil || advImg.Bounds().Dx() == 0 || code == "" {
		t.Fatal("invalid text advance result")
	}
}
