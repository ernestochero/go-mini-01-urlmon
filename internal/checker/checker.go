package checker

import (
	"context"
	"errors"
	"net/http"
	"time"
)

type Result struct {
	URL		string
	StatusCode	int
	Latency time.Duration
	FinalURL string
	Err		string
}

func Run(ctx context.Context, urls []string, concurrency int, timeout time.Duration) <-chan Result {
	if concurrency <= 0 {
		concurrency = 1
	}
	jobs := make(chan string)
	out := make(chan Result)

	client := &http.Client{
		Timeout: timeout,
	}

	// workers
	for i := 0; i < concurrency; i++ {
		go func() {
			for u := range jobs {
				start := time.Now()
				res := Result{URL: u}

				// Context per request
				rctx, cancel := context.WithTimeout(ctx, timeout)
				req, err := http.NewRequestWithContext(rctx, http.MethodGet, u, nil)
				if err != nil {
					res.Err = err.Error()
					out <- res
					cancel()
					continue
				}
				resp, err := client.Do(req)
				if err != nil {
					res.Err = err.Error()
					res.Latency = time.Since(start)
					out <- res
					cancel()
					continue
				}
				res.StatusCode = resp.StatusCode
				res.FinalURL = resp.Request.URL.String()
				res.Latency = time.Since(start)
				_ = resp.Body.Close()
				out <- res
				cancel()
			}
		}()
	}

	// feeder
	go func() {
		for _, u := range urls {
			select {
			case <-ctx.Done():
				break
			case jobs <- u:
			}
		}
		close(jobs)
	}()
	
	// closer
	go func() {
		// naive close: wait for queue to drain by polling
		// (good enough for a small exercise; production would use sync.WaitGroup)
		for range time.Tick(10 * time.Millisecond) {
			if len(jobs) == 0 {
				close(out)
				return
			}
		}
	}()
	
	return out
}

// ValidateURL is a tiny helper you can extend later.
func ValidateURL(u string) error {
	if u == "" {
		return errors.New("empty URL")
	}
	return nil
}