# Load Test Results

Load test run against `GET http://127.0.0.1:8080/api/v1/products/`.

## Test Configuration
- **Tool**: k6
- **Test Duration**: 30 seconds
- **Traffic Pattern**:
  - Ramp up from 0 to 20 VUs (10 seconds)
  - Steady state of 20 VUs (15 seconds)
  - Ramp down to 0 VUs (5 seconds)
- **Total Requests**: 907

## Latencies

| Percentile | Latency |
|---|---|
| **p50 (Median)** | 3.06 ms |
| **p90** | 3.48 ms |
| **p95** | 3.71 ms |

## Additional Metrics

| Metric | Value |
|---|---|
| Request Success Rate | 100.00% (907 / 907) |
| Request Failure Rate | 0.00% (0 / 907) |
| Throughput | 29.99 req/s |
| Average Request Duration | 3.08 ms |
| Minimum Request Duration | 1.59 ms |
| Maximum Request Duration | 5.89 ms |
| Data Received | 9.9 MB |
| Data Sent | 116 kB |
