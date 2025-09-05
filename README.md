# urlmon

```bash
# Run help
make run

# Example: check multiple URLs with concurrency=8 and timeout=3s
bin/urlmon -c 8 -t 3s https://google.com https://example.com https://httpbin.org/status/404

# From file (one URL per line)
bin/urlmon -c 8 -t 5s -f urls.txt > report.csv
```

**CSV columns:** `url,status_code,latency_ms,final_url,error`