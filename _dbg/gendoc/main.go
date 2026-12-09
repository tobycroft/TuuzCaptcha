package main

import (
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	captcha "github.com/tobycroft/TuuzCaptcha"
)

const docDir = "doc"

func mustWrite(name string, data []byte) {
	path := filepath.Join(docDir, name)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		panic(fmt.Sprintf("write %s: %v", path, err))
	}
	fmt.Printf("wrote %s (%d bytes)\n", path, len(data))
}

func fromDataURI(uri string) []byte {
	idx := strings.IndexByte(uri, ',')
	if idx < 0 {
		panic("invalid data uri: missing comma")
	}
	raw, err := base64.StdEncoding.DecodeString(uri[idx+1:])
	if err != nil {
		panic(fmt.Sprintf("decode data uri: %v", err))
	}
	return raw
}

func main() {
	if err := os.MkdirAll(docDir, 0o755); err != nil {
		panic(err)
	}

	// 1. 经典静态验证码（PNG）
	c := captcha.New()
	v, _, err := c.Generate()
	if err != nil {
		panic(err)
	}
	png, err := c.Create(v)
	if err != nil {
		panic(err)
	}
	mustWrite("captcha.png", png)

	// 2. 算术验证码（加法 / 减法，PNG）
	c = captcha.New()
	c.Math = true
	v, _, err = c.Generate()
	if err != nil {
		panic(err)
	}
	png, err = c.Create(v)
	if err != nil {
		panic(err)
	}
	mustWrite("math.png", png)

	// 3. 心理视觉密码验证码（时间积分，GIF）
	// demo 展示用 Visibility=0.2（单帧约露出 1/4 文字像素），兼顾可读性与防截图隐蔽性；
	// 生产环境留空默认值即可保持单帧不可见的防截图特性。
	c = captcha.New()
	c.Dynamic = true
	c.Visibility = 0.2
	v, _, err = c.Generate()
	if err != nil {
		panic(err)
	}
	gif, err := c.Create(v)
	if err != nil {
		panic(err)
	}
	mustWrite("dynamic.gif", gif)

	// 4. 中文点击验证码（背景图 PNG）
	click, _, err := captcha.ClickSimple()
	if err != nil {
		panic(err)
	}
	mustWrite("click.png", fromDataURI(click.Bg))

	// 5. 滑动验证码（背景图 + 滑块图 PNG）
	slide, _, err := captcha.SlideSimple()
	if err != nil {
		panic(err)
	}
	mustWrite("slide_bg.png", fromDataURI(slide.Bg))
	mustWrite("slide_block.png", fromDataURI(slide.Block))

	// 6. 文字验证码（PNG）
	textURI, _, err := captcha.TextSimple("text")
	if err != nil {
		panic(err)
	}
	mustWrite("text.png", fromDataURI(textURI))

	// 7. GIF 验证码 - 持久化（视觉暂留）
	persistURI, _, err := captcha.GifSimple("text", false, 0)
	if err != nil {
		panic(err)
	}
	mustWrite("gif_persistence.gif", fromDataURI(persistURI))

	// 8. GIF 验证码 - 逐帧字符
	charURI, _, err := captcha.GifCharacterSimple(1000)
	if err != nil {
		panic(err)
	}
	mustWrite("gif_character.gif", fromDataURI(charURI))

	fmt.Println("all doc demo images regenerated")
}
