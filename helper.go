package captcha

// Src 返回验证码图片的 URL 路径。
func Src(id string) string {
	if id == "" {
		return "/captcha"
	}
	return "/captcha/" + id
}

// ImgHTML 返回一个可点击刷新的验证码 <img> 标签。
func ImgHTML(id, domid string) string {
	src := Src(id)

	dom := ""
	if domid != "" {
		dom = "id='" + domid + "'"
	}

	return "<img src='" + src + "' alt='captcha' " + dom +
		" onclick='this.src=\"" + src + "?\"+Math.random();' />"
}
