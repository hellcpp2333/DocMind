package redis

import (
	"fmt"

	"DocMind/config"
)

// GenerateCaptcha 生成邮箱验证码的 Redis 键。
func GenerateCaptcha(email string) string {
	return fmt.Sprintf(config.DefaultRedisKeyConfig.CaptchaPrefix, email)
}
