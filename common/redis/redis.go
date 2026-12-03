package redis

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"DocMind/config"

	redisCli "github.com/redis/go-redis/v9"
)

var Rdb *redisCli.Client

func Init() error {
	conf := config.GetConfig()
	addr := conf.RedisHost + ":" + strconv.Itoa(conf.RedisPort)
	client := redisCli.NewClient(&redisCli.Options{
		Addr:     addr,
		Password: conf.RedisPassword,
		DB:       conf.RedisDb,
		Protocol: 2,
	})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		_ = client.Close()
		return fmt.Errorf("ping redis: %w", err)
	}
	Rdb = client
	return nil
}

func Close() error {
	if Rdb == nil {
		return nil
	}
	err := Rdb.Close()
	Rdb = nil
	return err
}

func SetCaptchaForEmail(email, captcha string) error {
	if Rdb == nil {
		return fmt.Errorf("redis is not initialized")
	}
	key := GenerateCaptcha(email)
	expire := 2 * time.Minute
	return Rdb.Set(context.Background(), key, captcha, expire).Err()
}

func CheckCaptchaForEmail(email, userInput string) (bool, error) {
	if Rdb == nil {
		return false, fmt.Errorf("redis is not initialized")
	}
	ctx := context.Background()
	key := GenerateCaptcha(email)
	storedCaptcha, err := Rdb.Get(ctx, key).Result()
	if err != nil {
		if err == redisCli.Nil {
			return false, nil
		}
		return false, err
	}
	if !strings.EqualFold(storedCaptcha, userInput) {
		return false, nil
	}
	if err := Rdb.Del(ctx, key).Err(); err != nil {
		return false, fmt.Errorf("delete captcha: %w", err)
	}
	return true, nil
}
