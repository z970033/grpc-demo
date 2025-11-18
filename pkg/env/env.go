package env

import (
	"os"
)

var current string

// Init 初始環境
func Init() {
	current = os.Getenv("ENV")
	if current == "" {
		current = "local"
	}
}

// Get 取目前環境
func Get() string {
	return current
}

// IsDev 確認環境
func IsDev() bool { return current == "dev" }

// IsQA 確認環境
func IsQA() bool { return current == "qa" }

// IsStaging 確認環境
func IsStaging() bool { return current == "staging" }

// IsProd 確認環境
func IsProd() bool { return current == "prod" }
