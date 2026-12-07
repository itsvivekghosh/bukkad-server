// k6 load test script for Bhukkad platform - 50K TPS target
// Run: k6 run --vus 500 --duration 180s scripts/k6/load-test-50k.js

import http from 'k6/http';
import { check, sleep } from 'k6';
import { Rate, Trend, Counter } from 'k6/metrics';
import { uuidv4 } from 'https://jslib.k6.io/k6-utils/1.4.0/index.js';

// Custom metrics
const errorRate = new Rate('error_rate');
const latency = new Trend('latency');
const requestsPerSecond = new Counter('requests_per_second');
const authLatency = new Trend('auth_latency');
const orderLatency = new Trend('order_latency');
const catalogLatency = new Trend('catalog_latency');

// Configuration
const BASE_URL = __ENV.BASE_URL || 'https://api.bhukkad.com';
const AUTH_URL = `${BASE_URL}/api/v1/auth`;
const CATALOG_URL = `${BASE_URL}/api/v1/catalog`;
const COMMERCE_URL = `${BASE_URL}/api/v1/commerce`;

// Test stages for 50K TPS
export const options = {
  scenarios: {
    ramp_up: {
      executor: 'ramping-vus',
      startVUs: 50,
      stages: [
        { duration: '1m', target: 100 },   // Warm up
        { duration: '2m', target: 500 },   // 5K TPS
        { duration: '5m', target: 1000 },  // 10K TPS
        { duration: '8m', target: 2500 },  // 25K TPS
        { duration: '10m', target: 5000 }, // 50K TPS
        { duration: '5m', target: 5000 },  // Sustain 50K TPS
        { duration: '3m', target: 0 },     // Cool down
      ],
      gracefulRampDown: '30s',
    },
  },
  thresholds: {
    http_req_duration: ['p(95)<500', 'p(99)<1000'],
    http_req_failed: ['rate<0.01'],
    error_rate: ['rate<0.01'],
    latency: ['p(95)<500'],
    auth_latency: ['p(95)<200'],
    order_latency: ['p(95)<800'],
    catalog_latency: ['p(95)<300'],
  },
  tags: {
    test_type: 'load_test',
    target_tps: '50000',
    environment: __ENV.ENVIRONMENT || 'staging',
  },
};

// Shared state
let authTokens = new Map();
let userIds = [];

export function setup() {
  const users = [];
  const numUsers = 500;
  
  for (let i = 0; i < numUsers; i++) {
    const email = `loadtest50k-${uuidv4()}@bhukkad.test`;
    const password = 'LoadTest123!';
    
    const registerRes = http.post(`${AUTH_URL}/register`, JSON.stringify({
      email,
      password,
      first_name: 'Load',
      last_name: `Test50k${i}`,
      phone: `+91${Math.floor(Math.random() * 9000000000) + 1000000000}`,
    }), {
      headers: { 'Content-Type': 'application/json' },
    });
    
    if (registerRes.status === 201) {
      const body = JSON.parse(registerRes.body);
      users.push({
        email,
        password,
        userId: body.user?.id,
        accessToken: body.accessToken,
        refreshToken: body.refreshToken,
      });
    }
  }
  
  console.log(`Created ${users.length} test users for 50K TPS`);
  return { users };
}

export function teardown(data) {
  console.log('50K TPS load test completed');
  console.log(`Total users: ${data.users.length}`);
}

export default function (data) {
  const user = data.users[Math.floor(Math.random() * data.users.length)];
  const headers = {
    'Content-Type': 'application/json',
    'Authorization': `Bearer ${user.accessToken}`,
  };
  
  const scenario = Math.random();
  
  if (scenario < 0.4) {
    // 40% - Catalog browsing (read heavy)
    testCatalog(headers);
  } else if (scenario < 0.6) {
    // 20% - Authentication
    testAuth(user, headers);
  } else if (scenario < 0.85) {
    // 25% - Order flow
    testOrderFlow(user, headers);
  } else {
    // 15% - Profile management
    testProfile(headers);
  }
  
  sleep(Math.random() * 1.5 + 0.3);
}

function testCatalog(headers) {
  const searchRes = http.get(`${CATALOG_URL}/restaurants/search?lat=12.9716&lng=77.5946&radius=5000`, {
    headers,
    tags: { name: 'search_restaurants' },
  });
  
  check(searchRes, {
    'search status 200': (r) => r.status === 200,
  });
  
  latency.add(searchRes.timings.duration);
  catalogLatency.add(searchRes.timings.duration);
  requestsPerSecond.add(1);
  errorRate.add(searchRes.status !== 200);
  
  if (searchRes.status === 200) {
    const restaurants = searchRes.json();
    if (restaurants.length > 0) {
      const restaurant = restaurants[Math.floor(Math.random() * restaurants.length)];
      
      const menuRes = http.get(`${CATALOG_URL}/restaurants/${restaurant.id}/menu`, {
        headers,
        tags: { name: 'get_menu' },
      });
      
      check(menuRes, { 'menu status 200': (r) => r.status === 200 });
      catalogLatency.add(menuRes.timings.duration);
      errorRate.add(menuRes.status !== 200);
    }
  }
}

function testAuth(user, headers) {
  const refreshRes = http.post(`${AUTH_URL}/refresh`, JSON.stringify({
    refresh_token: user.refreshToken,
  }), {
    headers: { 'Content-Type': 'application/json' },
    tags: { name: 'refresh_token' },
  });
  
  check(refreshRes, {
    'refresh status 200': (r) => r.status === 200,
    'has new access token': (r) => r.json().accessToken !== undefined,
  });
  
  authLatency.add(refreshRes.timings.duration);
  errorRate.add(refreshRes.status !== 200);
  
  if (refreshRes.status === 200) {
    const body = JSON.parse(refreshRes.body);
    user.accessToken = body.accessToken;
    user.refreshToken = body.refreshToken;
    headers.Authorization = `Bearer ${user.accessToken}`;
  }
}

function testOrderFlow(user, headers) {
  const cartRes = http.post(`${COMMERCE_URL}/cart`, JSON.stringify({
    customer_id: user.userId,
    menu_item_id: 'test-menu-item-id',
    item_name: 'Test Item',
    quantity: 1,
    unit_price: 100,
  }), {
    headers,
    tags: { name: 'add_to_cart' },
  });
  
  check(cartRes, { 'cart status 200/201': (r) => r.status === 200 || r.status === 201 });
  
  orderLatency.add(cartRes.timings.duration);
  errorRate.add(!(cartRes.status === 200 || cartRes.status === 201));
  
  let cartId = null;
  if (cartRes.status === 200 || cartRes.status === 201) {
    cartId = cartRes.json().id;
  }
  
  if (cartId) {
    const orderRes = http.post(`${COMMERCE_URL}/orders`, JSON.stringify({
      cart_id: cartId,
      delivery_address_id: 'test-address-id',
      payment_method: 'CASH_ON_DELIVERY',
    }), {
      headers,
      tags: { name: 'place_order' },
    });
    
    check(orderRes, { 'order status 200/201': (r) => r.status === 200 || r.status === 201 });
    orderLatency.add(orderRes.timings.duration);
    errorRate.add(!(orderRes.status === 200 || orderRes.status === 201));
  }
}

function testProfile(headers) {
  const profileRes = http.get(`${BASE_URL}/api/v1/customers/profile`, {
    headers,
    tags: { name: 'get_profile' },
  });
  
  check(profileRes, { 'profile status 200': (r) => r.status === 200 });
  latency.add(profileRes.timings.duration);
  errorRate.add(profileRes.status !== 200);
}