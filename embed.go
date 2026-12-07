package captcha

import "embed"

// assetsFS 内嵌验证码所需的字体与背景图片资源。
//
//go:embed assets
var assetsFS embed.FS
