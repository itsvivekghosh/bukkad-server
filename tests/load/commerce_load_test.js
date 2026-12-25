import http from 'k6/http';
import { check, sleep } from 'k6';

export const options = {
  stages: [
    { duration: '2m', target: 100 }, // Ramp up to 100 VUs
    { duration: '5m', target: 1000 }, // Ramp up to 1000 VUs
    { duration: '2m', target: 100 }, // Ramp down to 100 VUs
    { duration: '1m', target: 0 },    // Scale down to 0
  ],
  thresholds: {
    http_request_duration: ['p(95)<500'], // 95% of requests under 500ms
    http_req_failed: ['rate<0.01'],       // Error rate under 1%
  },
};

const BASE_URL = 'http://localhost:8090';

export default function () {
  // Test catalog endpoint
  const catalogRes = http.get(`${BASE_URL}/api/v1/restaurants?limit=5`);
  check(catalogRes, {
    'catalog status is 200': (r) => r.status === 200,
    'catalog has data': (r) => r.json().length > 0,
  });

  sleep(1);

  // Test auth login
  const loginRes = http.post(`${BASE_URL}/api/v1/auth/login`, JSON.stringify({
    email: 'test@example.com',
    password: 'Password123!',
  }), {
    headers: { 'Content-Type': 'application/json' },
  });
  check(loginRes, {
    'login status is 200': (r) => r.status === 200,
    'login has token': (r) => r.json().access_token !== undefined,
  });

  sleep(1);

  // Test creating an order (if token available)
  if (loginRes.status === 200) {
    const token = loginRes.json().access_token;
    const orderRes = http.post(`${BASE_URL}/api/v1/orders`, JSON.stringify({
      restaurantId: 1,
      idempotencyKey: `load-test-${__VU}-${__ITER}`,
      items: [
        {
          menuItemId: 1,
          name: 'Test Item',
          unitPrice: 10.99,
          quantity: 1,
        },
      ],
    }), {
      headers: {
        'Content-Type': 'application/json',
        'Authorization': `Bearer ${token}`,
      },
    });
    check(orderRes, {
      'order create status is 201': (r) => r.status === 201,
      'order has id': (r) => r.json().id > 0,
    });
  }

  sleep(1);
}