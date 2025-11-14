package env

import (
	"os"
)

var current string

func Init() {
	current = os.Getenv("ENV")
	if current == "" {
		current = "local"
	}
}

func Get() string {
	return current
}

func IsDev() bool     { return current == "dev" }
func IsQA() bool      { return current == "qa" }
func IsStaging() bool { return current == "staging" }
func IsProd() bool    { return current == "prod" }
