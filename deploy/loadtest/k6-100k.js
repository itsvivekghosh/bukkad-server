import http from 'k6/http';
import { check, sleep } from 'k6';

export const options = {
	scenarios: {
		ramp_100k: {
			executor: 'ramping-vus',
			startVUs: 1000,
			stages: [
				{ duration: '5m', target: 1000 },
				{ duration: '5m', target: 10000 },
				{ duration: '10m', target: 50000 },
				{ duration: '10m', target: 100000 },
			],
			gracefulRampDown: '30s',
		},
	},
	thresholds: {
		http_req_duration: ['p(99)<500'],
		http_req_failed: ['rate<0.01'],
	},
};

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';
const ORDERS_URL = __ENV.ORDERS_URL || 'http://localhost:8082';
const TOKEN = __ENV.TOKEN || 'Bearer REPLACE_WITH_VALID_TOKEN';

const orderPayload = JSON.stringify({
	restaurant_id: 'rest-1',
	items: [{ menu_item_id: 'item-1', quantity: 1 }],
	delivery_address: {
		line1: '123 Test Street',
		city: 'Bengaluru',
	},
	payment_method: 'UPI',
});

export default function () {
	const liveRes = http.get(`${BASE_URL}/health/live`);
	check(liveRes, {
		'live is 200': (r) => r.status === 200,
	});

	const orderRes = http.post(`${ORDERS_URL}/api/v1/orders`, orderPayload, {
		headers: {
			'Content-Type': 'application/json',
			Authorization: TOKEN,
		},
	});
	check(orderRes, {
		'order accepted': (r) => r.status === 200 || r.status === 201,
	});

	sleep(1);
}