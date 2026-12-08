# TuuzCaptcha

本库移植自 think-captcha（ThinkPHP）、TuuzGoWeb 与 AOSSTP8 的验证码实现，提供统一、开箱即用的 Go 版验证码类库。

- 支持字母数字、中文、算术（加法 / 减法）三种经典验证码
- 支持心理视觉密码（时间积分）验证码：GIF 多帧叠加还原文字
- 支持中文点击、滑块拼图、文字图片、GIF 动画四类独立验证码，各提供 advance / simple 两套接口
- 支持背景图、混淆曲线、杂点干扰
- 支持自定义字体、颜色、尺寸、透明度
- 字体与背景图资源通过 `go:embed` 内嵌，库可独立分发
- 校验值使用 BCrypt 哈希，与 think-captcha 的 `password_hash`/`password_verify` 行为对齐

## 安装

```bash
go get github.com/tobycroft/TuuzCaptcha
```

## 效果展示

### 经典静态验证码（PNG）

![经典静态验证码](doc/captcha.png)

### 算术验证码（加法 / 减法）

![算术验证码](doc/math.png)

### 心理视觉密码验证码（GIF，时间积分）

![心理视觉密码验证码](doc/dynamic.gif)

### 中文点击验证码

![中文点击验证码](doc/click.png)

### 滑动验证码

背景图：

![滑动背景图](doc/slide_bg.png)

滑块图：

![滑块图](doc/slide_block.png)

### 文字验证码

![文字验证码](doc/text.png)

### GIF 验证码

持久化（视觉暂留）：

![持久化 GIF](doc/gif_persistence.gif)

逐帧字符：

![逐帧字符 GIF](doc/gif_character.gif)

## 快速开始

<details>
<summary>经典验证码（字母数字 / 中文 / 算术）</summary>

```go
package main

import (
	"fmt"

	captcha "github.com/tobycroft/TuuzCaptcha"
)

func main() {
	c := captcha.New()

	// 生成验证码内容与校验值（key 请保存到会话中）
	value, key, err := c.Generate()
	if err != nil {
		panic(err)
	}

	// 输出 PNG 图片
	pngBytes, err := c.Create(value)
	if err != nil {
		panic(err)
	}
	_ = pngBytes // 写入 HTTP 响应

	// 校验用户输入
	if c.Check("用户输入的验证码", key) {
		fmt.Println("验证通过")
	}
}
```

**算术验证码（加法 / 减法）**

```go
c := captcha.New()
c.Math = true

value, key, _ := c.Generate() // 随机生成加法或减法算式，形如 "12 + 34 = " 或 "24 - 5 = "
                              // 减法保证被减数不小于减数，结果非负；key 为算式答案
png, _ := c.Create(value)
```

> 文字验证码的 simple / advance 接口同样支持算术：`captcha.TextSimple("math")` /
> `captcha.TextAdvance("math")`，内部也会随机生成加法或减法算式。

**中文验证码**

```go
c := captcha.New()
c.UseZh = true

value, key, _ := c.Generate()
png, _ := c.Create(value)
```

**API 模式（返回 base64 data URI）**

```go
c := captcha.New()

value, key, _ := c.Generate()
img, _ := c.CreateAPI(value) // "data:image/png;base64,..."
```

</details>

<details>
<summary>心理视觉密码验证码（时间积分）</summary>

开启 `Dynamic` 后，`Create`/`CreateAPI` 返回 GIF 动画。验证码文字像素被拆分到多帧“份额”中，
**默认每个文字像素在约 1/4 的帧中出现**，单帧截图只露出随机散布的约 1/4 像素（无法辨认），
人眼/浏览器通过帧的快速播放完成“时间积分”后即可看到清晰文字，从而有效对抗单帧截图 OCR。
心理视觉密码模式下文字默认放大绘制、并施加波形扭曲，以保证积分后的浅灰笔画依然清晰可读、且更难被截图还原。

```go
c := captcha.New()
c.Dynamic = true
c.Frames = 8    // 帧数（默认 8）
c.Fps = 40      // 播放帧率（默认 40）
// c.UseDistort = true  // 是否对文字施加波形扭曲（默认 true）
// Visibility 默认 0 = 平衡模式：每帧约露出 1/4 文字像素，单帧不可见、动画清晰可读；
// 如需更亮可调大（0~1），但会降低单帧隐蔽性；调到 1 则每帧完整显示文字
// c.Visibility = 0.3

value, key, _ := c.Generate()
gif, _ := c.Create(value)        // 返回 GIF 字节流
uri, _ := c.CreateAPI(value)     // "data:image/gif;base64,..."
```

如需在服务端还原/验证图像内容，可使用时间积分辅助函数：

```go
frames, _ := c.DynamicFrames(value)          // []*image.Gray 各时间帧
integrated := captcha.Integrate(frames)       // 时间积分后的灰度图（文字可读）
integrated2, _ := captcha.IntegrateGIF(gif)   // 直接对 GIF 字节流做积分
```

</details>

<details>
<summary>中文点击验证码</summary>

```go
// simple：直接返回可交付前端的 result 与校验 key
result, key, err := captcha.ClickSimple()
// result.Bg             背景图 data URI
// result.Tip            提示语
// result.TargetsCount   需依次点击的目标数量
// result.BgWidth/Height 背景尺寸
// key 保存到服务端会话，切勿返回给客户端

// 用户提交点击坐标后校验（单点容差半径 22px）
var clicks []captcha.ClickAnswer // 形如 [{x,y}, ...]，顺序与提示一致
if captcha.CheckClick(clicks, key) {
    // 验证通过
}

// advance：返回原始图像，供自定义编码/存储/校验
img, targets, tip, err := captcha.ClickAdvance() // *image.NRGBA, []ClickTarget, string
```

</details>

<details>
<summary>滑动验证码</summary>

```go
result, key, err := captcha.SlideSimple()
// result.Bg / result.Block  背景图 / 滑块图 data URI
// result.Y                  滑块初始纵向位置
// key 保存到服务端会话，切勿返回给客户端

if captcha.CheckSlide(userX, key) { // 容差 ±4px
    // 验证通过
}

// advance：返回原始图像与几何信息
bg, block, shape, err := captcha.SlideAdvance() // *image.NRGBA, *image.NRGBA, SlideShape
```

</details>

<details>
<summary>文字验证码</summary>

```go
// simple
uri, key, err := captcha.TextSimple("number") // typ: text / number / letters / chinese / math
if captcha.Check("1234", key) {
    // 验证通过
}

// advance
img, code, err := captcha.TextAdvance("math") // *image.NRGBA, string
```

</details>

<details>
<summary>GIF 验证码</summary>

```go
// 持久化（视觉暂留）GIF：单帧仅散布竖条，人眼通过视觉暂留还原答案
uri, key, err := captcha.GifSimple("text", false, 0) // typ: text / number / letters
// fast 为 true 时帧间隔更短；strips 为每帧竖条数量，<=0 默认 4，可设为 6、8 等（均匀分布）
raw, code, err := captcha.GifAdvance("number", true, 6)

// 逐帧字符 GIF：每个字符一帧逐帧“跳入”视野
uri, key, err := captcha.GifCharacterSimple(1000) // delayMs 为每个字符停留时长(ms)，<=0 默认 1000，可设为 500 等
raw, code, err := captcha.GifCharacterAdvance(500)
```

> key 说明：文字 / GIF 的 `key` 为答案的 BCrypt 哈希，使用现有 `Check(code, key)` 校验；
> 点击 / 滑动因需按容差比较坐标，`key` 为答案序列化字符串（JSON / 数字），请保存到服务端会话并切勿返回客户端。

</details>

<details>
<summary>自定义配置</summary>

```go
c := captcha.New()
c.Length = 4
c.FontSize = 30
c.UseImgBg = true
c.Bg = []int{255, 255, 255}
```

</details>

## 配置项

| 字段 | 默认值 | 说明 |
| --- | --- | --- |
| Length | 5 | 验证码位数 |
| CodeSet | `2345678abcdefhijkmnpqrstuvwxyzABCDEFGHJKLMNPQRTUVWXY` | 验证码字符集合 |
| Expire | 1800 | 验证码过期时间（秒） |
| UseZh | false | 是否使用中文验证码 |
| UseImgBg | false | 是否使用背景图片 |
| FontSize | 25 | 验证码字体大小(px) |
| UseCurve | true | 是否画混淆曲线 |
| UseNoise | true | 是否添加杂点 |
| Fontttf | "" | 验证码字体，不设置则随机 |
| Bg | [243, 251, 254] | 背景颜色 RGB |
| ImageH / ImageW | 0 | 图片高度/宽度，0 为自动计算 |
| Alpha | 0 | 透明度，0 不透明，127 全透明 |
| Math | false | 是否使用算术验证码（随机生成加法或减法算式，减法结果非负） |
| API | false | 是否采用 API 模式生成 |
| Dynamic | false | 是否使用心理视觉密码（时间积分）验证码 |
| UseDistort | true | 是否对文字施加波形扭曲，提升对抗截图/OCR 的能力 |
| Frames | 8 | 时间积分帧数 |
| Fps | 40 | 动画帧率 |
| Visibility | 0 | 每个文字像素出现的帧比例（0~1）；0 为平衡模式，每帧约露出 1/4 文字像素，单帧截图不可见、动画清晰可读 |

## 辅助函数

```go
captcha.Src("id")        // => "/captcha/id"
captcha.ImgHTML("", "")  // => 可点击刷新的 <img> 标签
```

## License

Apache-2.0