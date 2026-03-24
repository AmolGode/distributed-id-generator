import http from 'k6/http';
import { check, sleep } from 'k6';

// Ramp up to 1000 users over ~2.5 min, hold, then ramp down
export const options = {
  stages: [
    { duration: '30s', target: 100  },  // ramp up to 100 users
    { duration: '1m',  target: 500  },  // ramp up to 500 users
    { duration: '1m',  target: 1000 },  // ramp up to 1000 users
    { duration: '2m',  target: 1000 },  // hold at 1000 users
    { duration: '30s', target: 0    },  // ramp down
  ],
  thresholds: {
    http_req_duration: ['p(95)<500'],   // 95% of requests under 500ms
    http_req_failed:   ['rate<0.01'],   // less than 1% errors
  },
};

export default function () {
  const res = http.post(
    'http://localhost:8000/api/payment/',
    JSON.stringify({ amount: '99.99', currency: 'USD' }),
    { headers: { 'Content-Type': 'application/json' } }
  );

  check(res, {
    'status is 201':         (r) => r.status === 201,
    'has payment_id':        (r) => JSON.parse(r.body).payment_id !== undefined,
    'response time < 500ms': (r) => r.timings.duration < 500,
  });

  sleep(0.1); // 100ms pause between requests per user
}
