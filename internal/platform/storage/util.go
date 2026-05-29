package storage

import (
	"crypto/rand"
	"math/big"
	"sync"
)

var (
	idChars = []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789")
	idMu    sync.Mutex
)

// randString 生成长度为 n 的随机字符串，用于避免文件名冲突。
func randString(n int) string {
	idMu.Lock()
	defer idMu.Unlock()

	result := make([]rune, n)
	for i := range result {
		idx, err := rand.Int(rand.Reader, big.NewInt(int64(len(idChars))))
		if err != nil {
			result[i] = idChars[i%len(idChars)]
			continue
		}
		result[i] = idChars[idx.Int64()]
	}
	return string(result)
}
