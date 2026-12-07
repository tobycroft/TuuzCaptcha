package captcha

import (
	"encoding/base64"
	"encoding/json"
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

// 本文件提供 simple（开箱即用）接口：直接返回可交付前端的 data URI、展示元信息，
// 以及用于后续校验的 key。key 请保存到服务端会话中，切勿返回给客户端。

// ClickResult 点击验证码 simple 接口返回结果。
type ClickResult struct {
	Bg           string `json:"bg"`            // 背景图 data URI
	Tip          string `json:"tip"`           // 提示语
	TargetsCount int    `json:"targets_count"` // 需依次点击的目标数量
	BgWidth      int    `json:"bg_width"`      // 背景图宽度
	BgHeight     int    `json:"bg_height"`     // 背景图高度
}

// SlideResult 滑动验证码 simple 接口返回结果。
type SlideResult struct {
	Bg          string `json:"bg"`           // 背景图 data URI
	Block       string `json:"block"`        // 滑块图 data URI
	Y           int    `json:"y"`            // 滑块初始纵向位置
	BlockWidth  int    `json:"block_width"`  // 滑块图宽度
	BlockHeight int    `json:"block_height"` // 滑块图高度
	BgWidth     int    `json:"bg_width"`     // 背景图宽度
	BgHeight    int    `json:"bg_height"`    // 背景图高度
	BlockSize   int    `json:"block_size"`   // 滑块边长
}

// ClickAnswer 用户提交的点击坐标。
type ClickAnswer struct {
	X int `json:"x"`
	Y int `json:"y"`
}

// ClickSimple 生成点击验证码，返回可直接交付前端的 result 与校验 key。
// key 为目标坐标 JSON（服务端保存，勿返回给客户端），用于 CheckClick 校验。
func ClickSimple() (*ClickResult, string, error) {
	img, targets, tip, err := ClickImage()
	if err != nil {
		return nil, "", err
	}
	raw, err := PNGData(img)
	if err != nil {
		return nil, "", err
	}
	key, err := json.Marshal(targets)
	if err != nil {
		return nil, "", err
	}
	return &ClickResult{
		Bg:           dataURI("image/png", raw),
		Tip:          tip,
		TargetsCount: len(targets),
		BgWidth:      ClickWidth,
		BgHeight:     ClickHeight,
	}, string(key), nil
}

// SlideSimple 生成滑动验证码，返回可直接交付前端的 result 与校验 key。
// key 为目标横坐标字符串（服务端保存，勿返回给客户端），用于 CheckSlide 校验。
func SlideSimple() (*SlideResult, string, error) {
	bg, block, shape, err := SlideImage()
	if err != nil {
		return nil, "", err
	}
	bgRaw, err := PNGData(bg)
	if err != nil {
		return nil, "", err
	}
	blockRaw, err := PNGData(block)
	if err != nil {
		return nil, "", err
	}
	return &SlideResult{
		Bg:          dataURI("image/png", bgRaw),
		Block:       dataURI("image/png", blockRaw),
		Y:           shape.Y,
		BlockWidth:  shape.W,
		BlockHeight: shape.H,
		BgWidth:     SlideWidth,
		BgHeight:    SlideHeight,
		BlockSize:   BlockSize,
	}, fmt.Sprint(shape.X), nil
}

// TextSimple 生成文字验证码，返回 PNG data URI 与 BCrypt 校验 key。
// key 可交给现有 Check(code, key) 校验。typ 支持 text / number / letters / chinese / math。
func TextSimple(typ string) (string, string, error) {
	img, code, err := TextImage(typ)
	if err != nil {
		return "", "", err
	}
	raw, err := PNGData(img)
	if err != nil {
		return "", "", err
	}
	key, err := hashKey(code)
	if err != nil {
		return "", "", err
	}
	return dataURI("image/png", raw), key, nil
}

// GifSimple 生成持久化（视觉暂留）GIF 验证码，返回 data URI 与 BCrypt 校验 key。
// key 可交给现有 Check(code, key) 校验。typ 支持 text / number / letters。
// strips 为每帧散布的竖条数量（<=0 时默认 4，可设为 6、8 等，均匀分布）。
func GifSimple(typ string, fast bool, strips int) (string, string, error) {
	raw, code, err := GifAdvance(typ, fast, strips)
	if err != nil {
		return "", "", err
	}
	key, err := hashKey(code)
	if err != nil {
		return "", "", err
	}
	return dataURI("image/gif", raw), key, nil
}

// GifCharacterSimple 生成逐帧字符 GIF 验证码，返回 data URI 与 BCrypt 校验 key。
// key 可交给现有 Check(code, key) 校验。delayMs 为每个字符的停留时长（毫秒，
// <=0 时默认 1000，可设为 500 等）。
func GifCharacterSimple(delayMs int) (string, string, error) {
	raw, code, err := GifCharacterAdvance(delayMs)
	if err != nil {
		return "", "", err
	}
	key, err := hashKey(code)
	if err != nil {
		return "", "", err
	}
	return dataURI("image/gif", raw), key, nil
}

// CheckClick 校验用户点击坐标是否与目标一致（单点容差半径 22px）。
// clicks 为用户提交的点击坐标，key 为 ClickSimple 返回的校验 key（目标坐标 JSON）。
func CheckClick(clicks []ClickAnswer, key string) bool {
	if key == "" || len(clicks) == 0 {
		return false
	}
	var targets []ClickTarget
	if err := json.Unmarshal([]byte(key), &targets); err != nil {
		return false
	}
	if len(targets) != len(clicks) {
		return false
	}
	for i, t := range targets {
		dx := clicks[i].X - t.X
		dy := clicks[i].Y - t.Y
		if dx*dx+dy*dy > 22*22 {
			return false
		}
	}
	return true
}

// CheckSlide 校验用户滑动距离是否与目标一致（容差 ±4px）。
// x 为用户提交的横坐标，key 为 SlideSimple 返回的校验 key（目标横坐标字符串）。
func CheckSlide(x int, key string) bool {
	if key == "" {
		return false
	}
	var answer int
	if _, err := fmt.Sscan(key, &answer); err != nil {
		return false
	}
	d := x - answer
	if d < 0 {
		d = -d
	}
	return d <= 4
}

// hashKey 使用 BCrypt 生成校验密钥。
func hashKey(s string) (string, error) {
	h, err := bcrypt.GenerateFromPassword([]byte(s), 10)
	if err != nil {
		return "", err
	}
	return string(h), nil
}

// dataURI 将字节流编码为 base64 data URI。
func dataURI(mime string, raw []byte) string {
	return "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(raw)
}
