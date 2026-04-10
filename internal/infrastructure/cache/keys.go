package cache

import (
	"crypto/sha256"
	"fmt"
)

const keyPrefix = "bh:v1:get"

func JobsSearchCacheKey(rawQuery string) string {
	sum := sha256.Sum256([]byte(rawQuery))
	return fmt.Sprintf("%s:jobs:search:%x", keyPrefix, sum)
}

func JobsSearchCachePrefix() string {
	return keyPrefix + ":jobs:search:"
}

func JobByIDCacheKey(id string) string {
	return keyPrefix + ":jobs:id:" + id
}

func MeJobsCacheKey(userID string) string {
	return keyPrefix + ":me:jobs:" + userID
}

func MeApplicationsCacheKey(userID string) string {
	return keyPrefix + ":me:applications:" + userID
}

func JobApplicationsCacheKey(jobID string) string {
	return keyPrefix + ":jobs:applications:" + jobID
}
