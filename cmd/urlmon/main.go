package main

import (
	"bufio"
	"context"
	"encoding/csv"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/ernestochero/go-mini-01-urlmon/internal/checker"
)

func main() {
	var (
		concurrency int
		timeout     time.Duration
		file string
	)
	
	flag.IntVar(&concurrency, "c", 8, "Number of concurrent workers")
	flag.DurationVar(&timeout, "t", 5*time.Second, "Timeout for each URL check")
	flag.StringVar(&file, "f", "", "file with newline-separated URLs (optional)")
	flag.Parse()
	urls := flag.Args()

	if file != "" {
		f, err := os.Open(file)
		if err != nil {
			log.Fatalf("Failed to open file: %v", err)
		}
		defer f.Close()
		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			line := scanner.Text()
			if line != "" {
				urls = append(urls, line)
			}
		}
		if err := scanner.Err(); err != nil {
			log.Fatalf("Error reading file: %v", err)
		}
	}

	if len(urls) == 0 {
		fmt.Println("Usage: urlmon [-c N] [-t DURATION] [-f file] <url1> <url2> ...")
		flag.PrintDefaults()
		os.Exit(1)
	}

	ctx := context.Background()
	results := checker.Run(ctx, urls, concurrency, timeout)

	w := csv.NewWriter(os.Stdout)
	defer w.Flush()
	_ = w.Write([]string{"url", "status_code", "latency_ms", "final_url", "error"})
	for r := range results {
		_ = w.Write([]string{
			r.URL,
			fmt.Sprintf("%d", r.StatusCode),
			fmt.Sprintf("%d", r.Latency.Milliseconds()),
			r.FinalURL,
			r.Err,
		})
	}
}