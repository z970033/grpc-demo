package env

import (
	"os"
)

var current string

// Init 初始化環境設定
func Init() {
	current = os.Getenv("ENV")
	if current == "" {
		current = "local"
	}
}

// Get 返回環境
func Get() string {
	return current
}

// IsDev 返回環境
func IsDev() bool { return current == "dev" }

// IsQA 返回環境
func IsQA() bool { return current == "qatest" }

// IsStaging 返回環境
func IsStaging() bool { return current == "staging" }

// IsProd 返回環境
func IsProd() bool { return current == "prod" }
