package checker

import (
	"context"
	"errors"
	"net/http"
	"sync"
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
    var wg sync.WaitGroup
    wg.Add(concurrency)
    for i := 0; i < concurrency; i++ {
        go func() {
            defer wg.Done()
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
        defer close(jobs)
        for _, u := range urls {
            select {
            case <-ctx.Done():
                return
            case jobs <- u:
            }
        }
    }()
	
    // closer: wait for workers to finish, then close out
    go func() {
        wg.Wait()
        close(out)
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
