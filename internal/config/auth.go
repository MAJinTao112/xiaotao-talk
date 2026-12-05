package config

import (
	"errors"
	"os"
	"strings"
)

func JWTKey() ([]byte, error) {
	value := os.Getenv("XIAOTAO_TALK_JWT_SECRET")
	if value == "" {
		path := os.Getenv("XIAOTAO_TALK_JWT_SECRET_FILE")
		if path == "" {
			path, _ = findConfigFromWorkingDirectory("configs/jwt.local.key")
		}
		if path != "" {
			content, err := os.ReadFile(path)
			if err != nil {
				return nil, errors.New("cannot read JWT secret file")
			}
			value = strings.TrimSpace(string(content))
		}
	}
	if len(value) < 32 {
		return nil, errors.New("JWT secret must be at least 32 bytes; set XIAOTAO_TALK_JWT_SECRET or configs/jwt.local.key")
	}
	return []byte(value), nil
}
