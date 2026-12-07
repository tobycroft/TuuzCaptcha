package captcha

import "image"

// 本文件提供 advance（底层）接口：返回原始图像或字节流，供需要高度定制化的调用方使用。
// 调用方可以自行决定编码格式、存储方式、校验逻辑与展示方式。

// ClickAdvance 生成中文点击验证码，返回原始背景图、目标坐标（按提示顺序）与提示语。
func ClickAdvance() (*image.NRGBA, []ClickTarget, string, error) {
	return ClickImage()
}

// SlideAdvance 生成滑动验证码，返回原始背景图、滑块图与滑块几何信息。
func SlideAdvance() (*image.NRGBA, *image.NRGBA, SlideShape, error) {
	return SlideImage()
}

// TextAdvance 生成文字验证码，返回原始主图与答案。
// typ 支持 text / number / letters / chinese / math。
func TextAdvance(typ string) (*image.NRGBA, string, error) {
	return TextImage(typ)
}

// GifAdvance 生成持久化（视觉暂留）GIF 验证码，返回 GIF 字节流与答案。
// typ 支持 text / number / letters；fast 为 true 时帧间隔更短。
// strips 为每帧散布的竖条数量（<=0 时默认 4，可设为 6、8 等，均匀分布）。
func GifAdvance(typ string, fast bool, strips int) ([]byte, string, error) {
	img, code, err := TextImage(typ)
	if err != nil {
		return nil, "", err
	}
	raw, err := GIFData(img, fast, strips)
	if err != nil {
		return nil, "", err
	}
	return raw, code, nil
}

// GifCharacterAdvance 生成逐帧字符 GIF 验证码，返回 GIF 字节流与答案。
// delayMs 为每个字符的停留时长（毫秒，<=0 时默认 1000，可设为 500 等）。
func GifCharacterAdvance(delayMs int) ([]byte, string, error) {
	return RenderCharacterGIF(delayMs)
}
