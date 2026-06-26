package utils

import "sync"

type Result struct {
	IP   string
	Data interface{}
	Err  error
}

// ConcurrentExecute runs fn for each item with limited concurrency, returning results in order.
func ConcurrentExecute(items []string, concurrency int, fn func(item string) Result) []Result {
	if concurrency <= 0 {
		concurrency = 10
	}

	results := make([]Result, len(items))
	sem := make(chan struct{}, concurrency)
	var wg sync.WaitGroup

	for i, item := range items {
		wg.Add(1)
		sem <- struct{}{}
		go func(idx int, it string) {
			defer wg.Done()
			defer func() { <-sem }()
			results[idx] = fn(it)
		}(i, item)
	}

	wg.Wait()
	return results
}
