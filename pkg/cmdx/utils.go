package cmdx

import (
	"os"
	"runtime"
	"runtime/debug"
	"strings"

	"gopkg.in/yaml.v2" // 確保你有引入 yaml 套件
)

const (
	// Ctl 控端
	Ctl SourceName = "ctl"
	// Ag 管端
	Ag SourceName = "ag"
	// Mem 客端
	Mem SourceName = "mem"
	// Common 全端共用
	Common SourceName = "common"
	// Internal 內部
	Internal SourceName = "internal"
	// Ctlag 控管端
	Ctlag SourceName = "ctlag"
)

type (
	// SourceName 來源名稱
	SourceName string
)

// GetGoZeroVersion 取得當前 go-zero 版本
func GetGoZeroVersion() string {
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, dep := range info.Deps {
			if dep.Path == "github.com/zeromicro/go-zero" {
				return dep.Version
			}
		}
	}

	return "unknown"
}

// MergeYAML 合併 yaml 並回傳暫存檔路徑
func MergeYAML(files ...string) (string, error) {
	merged := make(map[string]interface{})

	for _, f := range files {
		// 檢查檔案是否存在
		if _, err := os.Stat(f); os.IsNotExist(err) {
			continue
		}

		b, err := os.ReadFile(f)
		if err != nil {
			return "", err
		}

		m := make(map[string]interface{})
		if err := yaml.Unmarshal(b, &m); err != nil {
			return "", err
		}

		for k, v := range m {
			merged[k] = v
		}
	}

	// 寫暫存檔
	tmpFile, err := os.CreateTemp("", "merged-*.yaml")
	if err != nil {
		return "", err
	}
	// 注意：這裡不建議在函式內 Close 後就沒了，
	// 如果外部需要讀取這個檔案，回傳路徑是正確的，但調用者要負責刪除。
	defer tmpFile.Close()

	out, err := yaml.Marshal(merged)
	if err != nil {
		return "", err
	}

	if _, err := tmpFile.Write(out); err != nil {
		return "", err
	}

	return tmpFile.Name(), nil
}

// GetSource 取得端口來源 - 依據cmd路徑
func GetSource() SourceName {
	_, file, _, ok := runtime.Caller(1)

	if !ok {
		return ""
	}

	file = strings.ReplaceAll(file, "\\", "/")

	var source SourceName

	if ok {
		// 2. 根據路徑特徵判斷
		switch {
		case strings.Contains(file, "/ctl/"):
			source = Ctl
		case strings.Contains(file, "/mem/"):
			source = Mem
		case strings.Contains(file, "/ag/"):
			source = Ag
		case strings.Contains(file, "/common/"):
			source = Common
		case strings.Contains(file, "/internal/"):
			source = Common
		default:
			source = ""
		}
	}

	return source
}
