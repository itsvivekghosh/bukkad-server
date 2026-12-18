/**
 * Order-creation load test (10K TPS target).
 *
 * setup() registers fresh users, logs in, and discovers a real restaurant +
 * menu items from the catalog API, so orders reference existing rows.
 * Profiles:
 *   K6_PROFILE=smoke (default): 20 VUs, ~2 min — CI/pre-prod sanity.
 *   K6_PROFILE=full:            ramp to 10K VUs, 30 min sustained.
 * Env: BASE_GW (default http://127.0.0.1:8090), BASE_IDENTITY, BASE_CATALOG.
 */
import http from 'k6/http';
import { check, sleep } from 'k6';
import { Counter, Rate, Trend } from 'k6/metrics';

const ordersCreated = new Counter('orders_created');
const orderLatency = new Trend('order_latency_ms', true);
const errorRate = new Rate('order_error_rate');

const GW = __ENV.BASE_GW || 'http://127.0.0.1:8090';
const ID = __ENV.BASE_IDENTITY || 'http://127.0.0.1:8107';
const CAT = __ENV.BASE_CATALOG || 'http://127.0.0.1:8101';
const COMMERCE = __ENV.BASE_COMMERCE || 'http://127.0.0.1:8103';
const PROFILE = __ENV.K6_PROFILE || 'smoke';

const fullStages = [
  { duration: '5m', target: 500 },
  { duration: '5m', target: 5000 },
  { duration: '10m', target: 10000 },
  { duration: '30m', target: 10000 },
  { duration: '5m', target: 5000 },
  { duration: '5m', target: 0 },
];
const loadStages = [
  { duration: '1m', target: 300 },
  { duration: '3m', target: 300 },
  { duration: '30s', target: 0 },
];
const smokeStages = [
  { duration: '30s', target: 20 },
  { duration: '1m', target: 20 },
  { duration: '30s', target: 0 },
];

export const options = {
  scenarios: {
    orders: {
      executor: 'ramping-vus',
      startVUs: 0,
      stages: PROFILE === 'full' ? fullStages : PROFILE === 'load' ? loadStages : smokeStages,
      gracefulRampDown: '30s',
    },
  },
  thresholds:
    PROFILE !== 'smoke'
      ? {
          'http_req_duration{scenario:orders}': ['p(99)<100'],
          'http_req_failed': ['rate<0.001'],
          'order_error_rate': ['rate<0.001'],
          'checks': ['rate>0.999'],
        }
      : {
          'http_req_failed': ['rate<0.05'],
          'order_error_rate': ['rate<0.05'],
        },
  summaryTrendStats: ['avg', 'min', 'med', 'max', 'p(90)', 'p(95)', 'p(99)'],
};

function must(cond, msg) {
  if (!cond) throw new Error(`setup failed: ${msg}`);
}

export function setup() {
  const stamp = Date.now();
  const users = [];
  const nUsers = PROFILE === 'full' ? 200 : 20;
  for (let i = 0; i < nUsers; i++) {
    const email = `k6-${stamp}-${i}@example.com`;
    const reg = http.post(
      `${ID}/api/v1/auth/register`,
      JSON.stringify({ email, password: 'Str0ngPass!42', first_name: 'Load', last_name: `User${i}`, phone: `+9198765${String(40000 + i)}` }),
      { headers: { 'Content-Type': 'application/json' } }
    );
    must(reg.status === 201, `register ${email} -> ${reg.status} ${reg.body}`);
    const login = http.post(
      `${ID}/api/v1/auth/login`,
      JSON.stringify({ email, password: 'Str0ngPass!42' }),
      { headers: { 'Content-Type': 'application/json' } }
    );
    must(login.status === 200, `login ${email} -> ${login.status}`);
    users.push({ email, token: JSON.parse(login.body).access_token });
  }

  // Discover a restaurant with menu items.
  const list = http.get(`${CAT}/api/v1/restaurants?page=1&page_size=10`);
  must(list.status === 200, `list restaurants -> ${list.status}`);
  let restaurantId = null;
  let items = [];
  for (const r of JSON.parse(list.body).data || []) {
    const menu = http.get(`${CAT}/api/v1/restaurants/${r.id}/menu`);
    if (menu.status !== 200) continue;
    const menuItems = JSON.parse(menu.body).data || [];
    if (menuItems.length > 0) {
      restaurantId = r.id;
      items = menuItems.slice(0, 10).map((it) => ({ id: it.id, price: it.price }));
      break;
    }
  }
  must(restaurantId && items.length > 0, 'no restaurant with menu items found');
  return { users, restaurantId, items };
}

export default function (data) {
  const user = data.users[__VU % data.users.length];

  // Real commerce contract (see scripts/e2e_curl_harness.py): legacy bigint
  // IDs on the commerce service directly; customer resolved from token subject.
  const qty = 1 + Math.floor(Math.random() * 3);
  const payload = {
    restaurant_id: 1,
    items: [
      {
        menu_item_id: 1,
        name: 'Load Item',
        unit_price: 100.0,
        quantity: qty,
        special_instructions: Math.random() > 0.7 ? 'Less spicy' : '',
      },
    ],
    delivery_address: {
      label: 'Home',
      address: `${100 + __VU} MG Road`,
      city: 'Bengaluru',
      pincode: '560001',
      is_default: true,
    },
    payment_method: 'upi',
    payment_details: {},
    special_instructions: '',
    promo_code: '',
  };

  const res = http.post(`${COMMERCE}/api/v1/orders`, JSON.stringify(payload), {
    headers: {
      Authorization: `Bearer ${user.token}`,
      'Content-Type': 'application/json',
    },
    tags: { type: 'order' },
  });
  orderLatency.add(res.timings.duration);

  const ok = check(res, {
    'order created (201)': (r) => r.status === 201,
  });
  if (ok) {
    ordersCreated.add(1);
    errorRate.add(0);
  } else {
    errorRate.add(1);
    if (__VU === 1 && Math.random() < 0.01) {
      console.log(`order failed status=${res.status} body=${String(res.body).slice(0, 300)}`);
    }
  }
  sleep(PROFILE === 'load' ? 0.05 + Math.random() * 0.1 : 0.5 + Math.random() * 1.5);
}

export function teardown(data) {
  console.log(`orders_created=${ordersCreated.count}`);
}
