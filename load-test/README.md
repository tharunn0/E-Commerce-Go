# Product Endpoint Load Testing

This directory contains the load testing configuration for the E-Commerce products API.

## Requirements

- [k6](https://k6.io/) installed locally

## Running the Load Test

You can run the load test directly using `k6`:

```bash
k6 run load-test/load_test.js
```

Or using the Makefile target:

```bash
make load-test
```

## Scenarios
The test simulates a ramp-up of traffic:
- **0 to 10s**: Ramps up from 0 to 20 concurrent virtual users (VUs)
- **10s to 25s**: Maintains a steady state of 20 concurrent VUs
- **25s to 30s**: Ramps down to 0 concurrent VUs

## Key Metrics to Observe
- `http_req_duration`: Look for `p(50)`, `p(90)`, and `p(95)` latencies representing the median, 90th, and 95th percentiles.
