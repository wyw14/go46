package client

import (
	"time"
	"example.com/go46/backoff"
)

func Expire(store *backoff.Store, cutoff time.Time) int { return store.DeleteBefore(cutoff) }
