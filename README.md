# TuuzCaptcha

think-captcha（PHP）的 Go 移植版验证码类库。

- 支持字母数字、中文、算术三种验证码
- 支持背景图、混淆曲线、杂点干扰
- 支持自定义字体、颜色、尺寸、透明度
- 字体与背景图资源通过 `go:embed` 内嵌，库可独立分发
- 校验值使用 BCrypt 哈希，与 think-captcha 的 `password_hash`/`password_verify` 行为对齐

## 安装

```bash
go get github.com/tobycroft/TuuzCaptcha
```

## 快速开始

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

### 算术验证码

```go
c := captcha.New()
c.Math = true

value, key, _ := c.Generate() // value 形如 "12 + 34 = "
png, _ := c.Create(value)
```

### 中文验证码

```go
c := captcha.New()
c.UseZh = true

value, key, _ := c.Generate()
png, _ := c.Create(value)
```

### API 模式（返回 base64 data URI）

```go
c := captcha.New()

value, key, _ := c.Generate()
img, _ := c.CreateAPI(value) // "data:image/png;base64,..."
```

### 自定义配置

```go
c := captcha.New()
c.Length = 4
c.FontSize = 30
c.UseImgBg = true
c.Bg = []int{255, 255, 255}
```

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
| Math | false | 是否使用算术验证码 |
| API | false | 是否采用 API 模式生成 |

## 辅助函数

```go
captcha.Src("id")        // => "/captcha/id"
captcha.ImgHTML("", "")  // => 可点击刷新的 <img> 标签
```

## License

Apache-2.0