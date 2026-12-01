package config

import (
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/BurntSushi/toml"
)

type MainConfig struct {
	AppName string `toml:"appName"`
	Host    string `toml:"host"`
	Port    int    `toml:"port"`
}

type MysqlConfig struct {
	Host         string `toml:"host"`
	Port         int    `toml:"port"`
	User         string `toml:"user"`
	Password     string `toml:"password"`
	DatabaseName string `toml:"databaseName"`
}

type RedisConfig struct {
	Host     string `toml:"host"`
	Port     int    `toml:"port"`
	Password string `toml:"password"`
	Db       int    `toml:"db"`
}

type AuthCodeConfig struct {
	AccessKeyID     string `toml:"accessKeyID"`
	AccessKeySecret string `toml:"accessKeySecret"`
	SignName        string `toml:"signName"`
	TemplateCode    string `toml:"templateCode"`
}

type LogConfig struct {
	LogPath string `toml:"logPath"`
}

type KafkaConfig struct {
	MessageMode string        `toml:"messageMode"`
	HostPort    string        `toml:"hostPort"`
	ChatTopic   string        `toml:"chatTopic"`
	Timeout     time.Duration `toml:"timeout"`
}

type StaticSrcConfig struct {
	StaticAvatarPath string `toml:"staticAvatarPath"`
	StaticFilePath   string `toml:"staticFilePath"`
}

type RPCConfig struct {
	Enabled              bool     `toml:"enabled"`
	EtcdEndpoints        []string `toml:"etcdEndpoints"`
	ListenAddr           string   `toml:"listenAddr"`
	AdvertiseAddr        string   `toml:"advertiseAddr"`
	RegistryTTL          int64    `toml:"registryTTL"`
	ClientTimeoutSeconds int      `toml:"clientTimeoutSeconds"`
}

type Config struct {
	MainConfig      `toml:"mainConfig"`
	MysqlConfig     `toml:"mysqlConfig"`
	RedisConfig     `toml:"redisConfig"`
	AuthCodeConfig  `toml:"authCodeConfig"`
	LogConfig       `toml:"logConfig"`
	KafkaConfig     `toml:"kafkaConfig"`
	StaticSrcConfig `toml:"staticSrcConfig"`
	RPCConfig       `toml:"rpcConfig"`
}

var config *Config

func LoadConfig() error {
	// 默认读取项目根目录下的本地配置，部署时可通过环境变量指定。
	configPath := "configs/config_local.toml"
	env := os.Getenv("XIAOTAO_TALK_CONFIG")
	if env == "" {
		env = os.Getenv("KAMA_CHAT_CONFIG") // 兼容旧部署
	}
	if env != "" {
		configPath = env
	} else if resolved, err := findConfigFromWorkingDirectory(configPath); err == nil {
		configPath = resolved
	}
	if _, err := toml.DecodeFile(configPath, config); err != nil {
		log.Fatal(err.Error())
		return err
	}
	return nil
}

func findConfigFromWorkingDirectory(relativePath string) (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		candidate := filepath.Join(dir, relativePath)
		if _, err := os.Stat(candidate); err == nil {
			return candidate, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", os.ErrNotExist
		}
		dir = parent
	}
}

func GetConfig() *Config {
	if config == nil {
		config = new(Config)
		_ = LoadConfig()
	}
	return config
}
