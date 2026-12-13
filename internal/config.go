package internal

import "sync"

type Config struct {
	mu sync.RWMutex
}
