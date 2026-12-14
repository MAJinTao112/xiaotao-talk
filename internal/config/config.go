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
	EtcdEndpoints        []string        `toml:"etcdEndpoints"`
	Namespace            string          `toml:"namespace"`
	RegistryTTL          int64           `toml:"registryTTL"`
	ClientTimeoutSeconds int             `toml:"clientTimeoutSeconds"`
	User                 ServiceEndpoint `toml:"user"`
	Chat                 ServiceEndpoint `toml:"chat"`
	Moment               ServiceEndpoint `toml:"moment"`
}

type ServiceEndpoint struct {
	ListenAddr    string `toml:"listenAddr"`
	AdvertiseAddr string `toml:"advertiseAddr"`
	HTTPListen    string `toml:"httpListen"`
	HTTPURL       string `toml:"httpURL"`
}

func (c RPCConfig) Endpoint(service string) ServiceEndpoint {
	var e ServiceEndpoint
	var grpcPort, httpPort string
	switch service {
	case "user":
		e, grpcPort = c.User, "9101"
	case "chat":
		e, grpcPort, httpPort = c.Chat, "9102", "8001"
	case "moment":
		e, grpcPort, httpPort = c.Moment, "9103", "8002"
	default:
		panic("unknown service: " + service)
	}
	if e.ListenAddr == "" {
		e.ListenAddr = "127.0.0.1:" + grpcPort
	}
	if e.AdvertiseAddr == "" {
		e.AdvertiseAddr = e.ListenAddr
	}
	if httpPort != "" {
		if e.HTTPListen == "" {
			e.HTTPListen = "127.0.0.1:" + httpPort
		}
		if e.HTTPURL == "" {
			e.HTTPURL = "http://127.0.0.1:" + httpPort
		}
	}
	return e
}

func (c RPCConfig) RegistryTarget(service string) string {
	if c.Namespace == "" {
		return "xiaotao-talk/grpc/v1/" + service
	}
	return c.Namespace + "/" + service
}

func (c RPCConfig) RegistryEndpoints() []string {
	if len(c.EtcdEndpoints) == 0 {
		return []string{"127.0.0.1:2379"}
	}
	return c.EtcdEndpoints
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
