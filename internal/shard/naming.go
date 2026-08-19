package shard

import (
	"fmt"
	"path/filepath"
	"strings"
)

func rotatedShardPath(basePath string, index int) string {
	if index <= 0 {
		return basePath
	}
	ext := filepath.Ext(basePath)
	stem := strings.TrimSuffix(basePath, ext)
	if ext == "" {
		ext = ".jsonl"
	}
	return fmt.Sprintf("%s_%03d%s", stem, index, ext)
}
