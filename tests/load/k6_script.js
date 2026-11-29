import http from 'k6/http';
import { check, sleep } from 'k6';

export const options = {
  stages: [
    { duration: '30s', target: 10 },   // ramp up
    { duration: '1m', target: 50 },    // steady state
    { duration: '30s', target: 100 },  // peak
    { duration: '30s', target: 0 },    // ramp down
  ],
  thresholds: {
    http_req_duration: ['p(95)<500', 'p(99)<1000'],
    http_req_failed: ['rate<0.05'],
  },
};

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8000';

export default function () {
  // Health check
  let res = http.get(`${BASE_URL}/health`);
  check(res, { 'health 200': (r) => r.status === 200 });

  // List restaurants
  res = http.get(`${BASE_URL}/api/v1/restaurants`);
  check(res, { 'restaurants 200': (r) => r.status === 200 });

  // Search
  res = http.get(`${BASE_URL}/api/v1/search?q=pizza`);
  check(res, { 'search 200': (r) => r.status === 200 });

  // Menu items
  res = http.get(`${BASE_URL}/api/v1/menu-items/restaurant/1`);
  check(res, { 'menu 200': (r) => r.status === 200 });

  // Orders
  res = http.get(`${BASE_URL}/api/v1/orders/customer/1`);
  check(res, { 'orders 200': (r) => r.status === 200 });

  // Posts
  res = http.get(`${BASE_URL}/api/v1/posts`);
  check(res, { 'posts 200': (r) => r.status === 200 });

  sleep(1);
}