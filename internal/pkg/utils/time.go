package utils

import "time"

func NowTS() string {
	return time.Now().UTC().Format(time.RFC3339Nano)
}
