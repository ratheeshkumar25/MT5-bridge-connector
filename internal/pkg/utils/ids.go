package utils

import (
	"fmt"
	"sync/atomic"
	"time"
)

var seq uint64

func ReqID() string {
	n := atomic.AddUint64(&seq, 1)
	return fmt.Sprintf("req-%d-%d", time.Now().UnixNano(), n)
}
