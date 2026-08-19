package shard

import "fmt"

func rotatedShardPath(basePath string, index int) string {
	if index <= 0 {
		return basePath
	}
	return fmt.Sprintf("%s_%03d", basePath, index)
}
