import http from 'k6/http';
import { check, sleep } from 'k6';
import { Rate, Trend, Counter } from 'k6/metrics';
import { SharedArray } from 'k6/data';

// Custom metrics
export const errorRate = new Rate('error_rate');
export const latency = new Trend('latency');
export const throughput = new Counter('throughput');

// Test configuration
export const options = {
  stages: [
    // Ramp up to 100K TPS
    { duration: '5m', target: 20000 },  // Warm up
    { duration: '10m', target: 50000 }, // Ramp to 50K
    { duration: '10m', target: 100000 }, // Ramp to 100K
    { duration: '30m', target: 100000 }, // Sustained 100K TPS
    { duration: '5m', target: 0 },      // Cool down
  ],
  thresholds: {
    http_req_duration: ['p(99)<500', 'p(99.9)<1000'],
    http_req_failed: ['rate<0.001'],
    checks: ['rate>0.999'],
  },
  // Enable distributed execution
  ext: {
    loadimpact: {
      projectID: __ENV.LOADIMPACT_PROJECT_ID,
      name: '100K TPS Load Test',
    },
  },
};

// Test data - shared across VUs
const baseUrls = new SharedArray('baseUrls', function() {
  return [
    { service: 'auth', url: 'http://auth-service:8080' },
    { service: 'catalog', url: 'http://catalog-service:8080' },
    { service: 'commerce', url: 'http://commerce-service:8103' },
    { service: 'identity', url: 'http://identity-service:8080' },
    { service: 'engagement', url: 'http://engagement-service:8104' },
    { service: 'notification', url: 'http://notification-service:8105' },
    { service: 'tenant', url: 'http://tenant-service:9090' }, // gRPC
  ];
});

const users = new SharedArray('users', function() {
  const users = [];
  for (let i = 1; i <= 100000; i++) {
    users.push({
      id: i,
      email: `user${i}@bhukkad.com`,
      password: 'TestPass123!',
    });
  }
  return users;
});

const products = new SharedArray('products', function() {
  const products = [];
  for (let i = 1; i <= 10000; i++) {
    products.push({
      id: i,
      name: `Product ${i}`,
      price: Math.floor(Math.random() * 10000) / 100,
    });
  }
  return products;
});

function getAuthToken(serviceUrl) {
  // Login to get token
  const loginRes = http.post(`${serviceUrl}/api/v1/auth/login`, JSON.stringify({
    email: 'loadtest@bhukkad.com',
    password: 'LoadTest123!',
  }, {
    headers: { 'Content-Type': 'application/json' },
  });
  
  if (loginRes.status === 200) {
    const body = JSON.parse(loginRes.body);
    return body.access_token;
  }
  return null;
}

export function setup() {
  // Pre-create test users and get auth tokens
  const authTokens = {};
  
  for (const service of baseUrls) {
    if (service.service !== 'tenant') { // tenant is gRPC
      const token = getAuthToken(service.url);
      if (token) {
        authTokens[service.service] = token;
      }
    }
  }
  
  return { authTokens };
}

export default function(data) {
  const authTokens = data.authTokens;
  const vu = __VU;
  const iter = __ITER;
  
  // Distribute load across services based on realistic traffic patterns
  const rand = Math.random();
  
  if (rand < 0.35) {
    // 35% - Catalog browsing (read-heavy)
    testCatalogBrowsing();
  } else if (rand < 0.55) {
    // 20% - Order placement (write-heavy)
    testOrderPlacement();
  } else if (rand < 0.70) {
    // 15% - Auth operations
    testAuthOperations();
  } else if (rand < 0.85) {
    // 15% - Engagement (reviews, likes, chat)
    testEngagement();
  } else if (rand < 0.95) {
    // 10% - Payments
    testPayments();
  } else {
    // 5% - Admin operations
    testAdminOperations();
  }
  
  sleep(0.001); // 1ms think time = ~1000 RPS per VU
}

function testCatalogBrowsing() {
  const service = baseUrls[1]; // catalog
  const product = products[Math.floor(Math.random() * products.length)];
  
  const params = {
    headers: {
      'Accept': 'application/json',
    },
  };
  
  // Search products
  const searchRes = http.get(`${service.url}/api/v1/catalog/products?search=test&limit=20`, {
    tags: { endpoint: 'catalog_search' },
  });
  
  check(searchRes, {
    'catalog search status 200': (r) => r.status === 200,
    'search latency < 100ms': (r) => r.timings.duration < 100,
  });
  
  latency.add(searchRes.timings.duration);
  throughput.add(1);
  errorRate.add(searchRes.status !== 200);
  
  // Get product details
  const detailRes = http.get(`${service.url}/api/v1/catalog/products/${product.id}`, {
    tags: { endpoint: 'catalog_detail' },
  });
  
  check(detailRes, {
    'product detail status 200': (r) => r.status === 200,
    'detail latency < 50ms': (r) => r.timings.duration < 50,
  });
  
  latency.add(detailRes.timings.duration);
  throughput.add(1);
  errorRate.add(detailRes.status !== 200);
  
  sleep(0.01);
}

function testOrderPlacement() {
  const service = baseUrls[2]; // commerce
  const authToken = authTokens['commerce'];
  
  if (!authToken) {
    errorRate.add(true);
    return;
  }
  
  const headers = {
    'Authorization': `Bearer ${authToken}`,
    'Content-Type': 'application/json',
    'Idempotency-Key': `loadtest-${__VU}-${__ITER}`,
  };
  
  const product = products[Math.floor(Math.random() * products.length)];
  const quantity = Math.floor(Math.random() * 5) + 1;
  
  // Create order
  const orderRes = http.post('http://commerce-service:8103/api/v1/orders', JSON.stringify({
    customer_id: Math.floor(Math.random() * 100000) + 1,
    items: [{
      product_id: product.id,
      quantity: quantity,
    }],
    delivery_address: {
      street: '123 Test St',
      city: 'Test City',
      state: 'TS',
      zip: '12345',
      country: 'US',
    },
    payment_method: 'credit_card',
  }), {
    headers: {
      'Authorization': `Bearer ${authTokens['auth']}`,
      'Content-Type': 'application/json',
      'Idempotency-Key': `loadtest-${__VU}-${__ITER}`,
    },
    tags: { endpoint: 'order_create' },
  });
  
  const orderSuccess = check(orderRes, {
    'order create status 201': (r) => r.status === 201,
    'order latency < 200ms': (r) => r.timings.duration < 200,
  });
  
  latency.add(orderRes.timings.duration);
  throughput.add(1);
  errorRate.add(!orderSuccess);
  
  if (!orderSuccess) {
    errorRate.add(true);
    return;
  }
  
  // Cancel order (to test cancellation flow)
  const orderBody = JSON.parse(orderRes.body);
  const cancelRes = http.post(`http://commerce-service:8103/api/v1/orders/${orderBody.id}/cancel`, null, {
    headers: {
      'Authorization': `Bearer ${authTokens['auth']}`,
      'Content-Type': 'application/json',
    },
    tags: { endpoint: 'order_cancel' },
  });
  
  check(cancelRes, {
    'order cancel status 200': (r) => r.status === 200,
  });
  
  latency.add(cancelRes.timings.duration);
  throughput.add(1);
  errorRate.add(cancelRes.status !== 200);
  
  sleep(0.01);
}

function testAuthOperations() {
  const service = baseUrls[0]; // auth
  
  // Login
  const loginRes = http.post(`${service.url}/api/v1/auth/login`, JSON.stringify({
    email: 'loadtest@bhukkad.com',
    password: 'LoadTest123!',
  }, {
    headers: { 'Content-Type': 'application/json' },
    tags: { endpoint: 'auth_login' },
  });
  
  const loginSuccess = check(loginRes, {
    'login status 200': (r) => r.status === 200,
    'login latency < 100ms': (r) => r.timings.duration < 100,
  });
  
  latency.add(loginRes.timings.duration);
  throughput.add(1);
  errorRate.add(!loginSuccess);
  
  if (!loginSuccess) {
    errorRate.add(true);
    return;
  }
  
  const body = JSON.parse(loginRes.body);
  const accessToken = body.access_token;
  
  // Get profile
  const profileRes = http.get(`${baseUrls[0].url}/api/v1/customers/profile`, {
    headers: { 'Authorization': `Bearer ${accessToken}` },
    tags: { endpoint: 'auth_profile' },
  });
  
  check(profileRes, {
    'profile status 200': (r) => r.status === 200,
    'profile latency < 50ms': (r) => r.timings.duration < 50,
  });
  
  latency.add(profileRes.timings.duration);
  throughput.add(1);
  errorRate.add(profileRes.status !== 200);
  
  sleep(0.01);
}

function testEngagement() {
  const service = baseUrls[4]; // engagement
  const authToken = authTokens['auth'];
  
  if (!authToken) return;
  
  const headers = {
    'Authorization': `Bearer ${authToken}`,
    'Content-Type': 'application/json',
  };
  
  // Get trending posts
  const trendingRes = http.get(`${service.url}/api/v1/social/trending`, {
    headers: { 'Authorization': `Bearer ${authToken}` },
    tags: { endpoint: 'engagement_trending' },
  });
  
  check(trendingRes, {
    'trending status 200': (r) => r.status === 200,
  });
  
  latency.add(trendingRes.timings.duration);
  throughput.add(1);
  errorRate.add(trendingRes.status !== 200);
  
  sleep(0.01);
}

function testPayments() {
  const service = baseUrls[2]; // commerce
  const authToken = authTokens['auth'];
  
  if (!authToken) return;
  
  const paymentRes = http.post('http://commerce-service:8103/api/v1/payments', JSON.stringify({
    amount: 100.00,
    currency: 'USD',
    payment_method: 'credit_card',
    payment_token: 'tok_loadtest',
  }, {
    headers: {
      'Authorization': `Bearer ${authToken}`,
      'Content-Type': 'application/json',
    },
    tags: { endpoint: 'payment_create' },
  });
  
  check(paymentRes, {
    'payment status 200/201': (r) => r.status === 200 || r.status === 201,
    'payment latency < 500ms': (r) => r.timings.duration < 500,
  });
  
  latency.add(paymentRes.timings.duration);
  throughput.add(1);
  errorRate.add(paymentRes.status !== 200 && paymentRes.status !== 201);
  
  sleep(0.01);
}

function testAdminOperations() {
  const service = baseUrls[5]; // admin (if running)
  const authToken = authTokens['auth'];
  
  if (!authToken) return;
  
  const headers = {
    'Authorization': `Bearer ${authToken}`,
    'Content-Type': 'application/json',
  };
  
  // Get dashboard stats
  const statsRes = http.get('http://admin-service:8102/api/v1/admin/dashboard', {
    headers: { 'Authorization': `Bearer ${authToken}` },
    tags: { endpoint: 'admin_dashboard' },
  });
  
  check(statsRes, {
    'admin dashboard status 200': (r) => r.status === 200,
  });
  
  latency.add(statsRes.timings.duration);
  throughput.add(1);
  errorRate.add(statsRes.status !== 200);
  
  sleep(0.01);
}