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

func randString(n int) string {
	idMu.Lock()
	defer idMu.Unlock()

	result := make([]rune, n)
	for i := range result {
		idx, err := rand.Int(rand.Reader, big.NewInt(int64(len(idChars))))
		if err != nil {
			// 极端 fallback：使用可预测值
			result[i] = idChars[i%len(idChars)]
			continue
		}
		result[i] = idChars[idx.Int64()]
	}
	return string(result)
}
