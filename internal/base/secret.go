package base

// MaskToken 脱敏 bot token，仅保留前 4 + 后 4 位，中间用 *** 替代。
// 用于日志打印，避免将完整 token 写入日志/监控系统。
// 例: "1234567890:ABCDEFGH...wxyz" → "1234***wxyz"
// 长度 <= 8 时返回固定 "***"，避免暴露过短 token 的大部分内容。
func MaskToken(t string) string {
	n := len(t)
	if n == 0 {
		return ""
	}
	if n <= 8 {
		return "***"
	}
	return t[:4] + "***" + t[n-4:]
}
