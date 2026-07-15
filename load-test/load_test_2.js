import http from 'k6/http';
import { sleep, check } from 'k6';

export const options = {
  stages: [
    { duration: '10s', target: 10 },  // Ramp-up to light load
    { duration: '20s', target: 30 },  // Ramp-up to peak stress load
    { duration: '20s', target: 30 },  // Sustain peak load
    { duration: '10s', target: 0 },   // Ramp-down
  ],
  thresholds: {
    // 1. Error Rate: Less than 1% of requests can fail
    http_req_failed: ['rate<0.01'], 
    
    // 2. Latency: 95% of requests must be under 200ms
    //             99% of requests must be under 500ms
    http_req_duration: ['p(95)<200', 'p(99)<500'], 
  },
};

// Base URL configuration
const BASE_URL = 'http://127.0.0.1:8080/api/v1';

export default function () {
  // Common headers (useful if your API requires a token)
  const params = {
    headers: {
      'Content-Type': 'application/json',
      'Authorization': 'Bearer mock-token-123',
    },
  };

  // --- Scenario 1: Fetching Products (GET) ---
  const getRes = http.get(`${BASE_URL}/products/`, params);
  
  check(getRes, {
    'GET status is 200': (r) => r.status === 200,
    'GET payload is valid': (r) => r.body.includes('id'),
  });

  sleep(1); // Think time before next action

  // --- Scenario 2: Creating a Product (POST) ---
  const payload = JSON.stringify({
    name: `Test Product ${Math.floor(Math.random() * 1000)}`,
    price: 29.99,
  });

  const postRes = http.post(`${BASE_URL}/products/`, payload, params);

  check(postRes, {
    'POST status is 201': (r) => r.status === 201,
  });

  // Pacing sleep before this virtual user starts their next loop iteration
  sleep(0.5); 
}
