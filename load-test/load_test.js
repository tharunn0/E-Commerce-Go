import http from 'k6/http';
import { sleep, check } from 'k6';

export const options = {
  stages: [
    { duration: '10s', target: 20 }, // ramp up to 20 users
    { duration: '15s', target: 20 }, // stay at 20 users
    { duration: '5s', target: 0 },  // ramp down
  ],
  thresholds: {
    http_req_failed: ['rate<0.01'], // less than 1% errors
  },
};

export default function () {
  const url = 'http://127.0.0.1:8080/api/v1/products/';
  const params = {
    headers: {
      'Content-Type': 'application/json',
    },
  };
  const res = http.get(url, params);
  check(res, {
    'status is 200': (r) => r.status === 200,
  });
  sleep(0.5); // sleep 0.5s between iterations per VU
}
