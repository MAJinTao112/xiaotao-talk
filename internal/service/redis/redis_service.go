package redis

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strconv"
	"time"

	"github.com/go-redis/redis/v8"
	"xiaotao-talk/internal/config"
	"xiaotao-talk/pkg/zlog"
)

var redisClient *redis.Client
var ctx = context.Background()

func init() {
	conf := config.GetConfig()
	host := conf.RedisConfig.Host
	port := conf.RedisConfig.Port
	password := conf.RedisConfig.Password
	db := conf.Db
	addr := host + ":" + strconv.Itoa(port)

	redisClient = redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})
}

func SetKeyEx(key string, value string, timeout time.Duration) error {
	return redisClient.Set(ctx, key, value, timeout).Err()
}

func GetKeyNilIsErr(key string) (string, error) {
	return redisClient.Get(ctx, key).Result()
}

func GetKeyWithPrefixNilIsErr(prefix string) (string, error) {
	var keys []string
	var err error

	for {
		// 使用 Keys 命令迭代匹配的键
		keys, err = redisClient.Keys(ctx, prefix+"*").Result()
		if err != nil {
			return "", err
		}

		if len(keys) == 0 {
			zlog.Info("没有找到相关前缀key")
			return "", redis.Nil
		}

		if len(keys) == 1 {
			zlog.Info(fmt.Sprintln("成功找到了相关前缀key", keys))
			return keys[0], nil
		} else {
			zlog.Error("找到了数量大于1的key，查找异常")
			return "", errors.New("找到了数量大于1的key，查找异常")
		}
	}

}

func DelKeysWithPattern(pattern string) error {
	for {
		keys, err := redisClient.Keys(ctx, pattern).Result()
		if err != nil {
			return err
		}

		if len(keys) == 0 {
			log.Println("没有找到对应key")
			return nil
		}

		if err := redisClient.Del(ctx, keys...).Err(); err != nil {
			return err
		}
		log.Println("成功删除相关对应key", keys)
	}
}

func DelKeysWithPrefix(prefix string) error {
	return DelKeysWithPattern(prefix + "*")
}
