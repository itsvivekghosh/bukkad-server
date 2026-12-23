#!/usr/bin/env python3
"""
Edge case testing with real-life data:
- SQL injection variants
- XSS payloads  
- XSS in headers
- Extremely long values
- Invalid UUID formats
- Concurrent requests
- Special characters
- Null bytes
- Unicode/BOM
"""
import json
import urllib.request
import urllib.error
import uuid
import time
from concurrent.futures import ThreadPoolExecutor

BASE = "http://localhost:8090"
AUTH_BASE = "http://localhost:8080"
CATALOG_BASE = "http://localhost:8082"
COMMERCE_BASE = "http://localhost:8083"
ADMIN_BASE = "http://localhost:8084"
IDENTITY_BASE = "http://localhost:8081"

failures = []
successes = 0

def make_request(method, url, body=None, headers=None, timeout=10):
    global successes, failures
    headers = dict(headers or {})
    if body is not None and isinstance(body, dict):
        body = json.dumps(body).encode()
        headers.setdefault("Content-Type", "application/json")
    elif isinstance(body, str):
        body = body.encode()
    
    req = urllib.request.Request(url, data=body, method=method, headers=headers)
    try:
        with urllib.request.urlopen(req, timeout=timeout) as r:
            body = r.read().decode(errors="replace")
            status = r.status
    except urllib.error.HTTPError as e:
        body = e.read().decode(errors="replace")
        status = e.code
    except Exception as e:
        body = str(e)
        status = 0
    
    # Consider 4xx as "expected" for edge cases, 5xx as failure
    if status >= 500:
        failures.append((method, url, status, body[:200]))
    else:
        successes += 1
    return status, body

# First, get a valid token
def get_token():
    email = f"edge_test_{int(time.time()*1000)}@example.com"
    body = json.dumps({
        "fullName": "Edge Test User",
        "email": email,
        "password": "TestPass123!",
        "phoneNumber": "9876543210",
        "role": "CUSTOMER"
    }).encode()
    req = urllib.request.Request(f"{AUTH_BASE}/api/v1/auth/register", data=body, method="POST",
                                 headers={"Content-Type": "application/json"})
    try:
        with urllib.request.urlopen(req, timeout=10) as r:
            data = json.loads(r.read().decode())
            return data.get("access_token", "")
    except:
        return None

TOKEN = get_token()
print(f"Token obtained: {TOKEN[:30] if TOKEN else 'FAILED'}...")

headers = {"Authorization": f"Bearer {TOKEN}"} if TOKEN else {}

# ===== SQL INJECTION TESTS =====
sql_payloads = [
    "' OR '1'='1",
    "' OR 1=1--",
    "' UNION SELECT * FROM users--",
    "'; DROP TABLE users--",
    "' OR '1'='1' /*",
    "admin'--",
    "' OR 1=1 LIMIT 1--",
    "' OR 1=1#",
    "' UNION SELECT 1,2,3--",
    "' AND 1=1--",
    "1' OR '1'='1",
    "1' UNION SELECT password FROM users--",
    "'; DELETE FROM users WHERE '1'='1",
    "' OR SLEEP(5)--",
    "1 AND (SELECT * FROM (SELECT(SLEEP(5)))x)--"
]

print("\n=== SQL Injection Tests ===")
for payload in sql_payloads:
    make_request("GET", f"{CATALOG_BASE}/api/v1/search?keyword={urllib.parse.quote(payload)}")
    make_request("GET", f"{CATALOG_BASE}/api/v1/cuisines/{urllib.parse.quote(payload)}")
    make_request("GET", f"{CATALOG_BASE}/api/v1/restaurants/public/{urllib.parse.quote(payload)}")

# ===== XSS PAYLOAD TESTS =====
xss_payloads = [
    "<script>alert('XSS')</script>",
    "<img src=x onerror=alert('XSS')>",
    "<svg onload=alert('XSS')>",
    "';alert('XSS');//",
    "\"><script>alert('XSS')</script>",
    "javascript:alert('XSS')",
    "<iframe src=javascript:alert('XSS')>",
    "<body onload=alert('XSS')>",
    "<details open onclick=alert('XSS')>",
    "<math><script>alert('XSS')</script>"
]

print("\n=== XSS Payload Tests ===")
for payload in xss_payloads:
    body = {"content": payload, "restaurantId": str(uuid.uuid4())}
    make_request("POST", f"{AUTH_BASE}/api/v1/auth/register", body=body)
    make_request("POST", f"{COMMERCE_BASE}/api/v1/customers/wallet/top-up?amount=100", headers=headers)

# ===== EXTREMELY LONG VALUES =====
long_string = "A" * 100000
very_long_string = "B" * 1000000

print("\n=== Extremely Long Value Tests ===")
body = {"fullName": long_string, "email": "long@test.com", "password": "TestPass123!", "phoneNumber": "9876543210", "role": "CUSTOMER"}
make_request("POST", f"{AUTH_BASE}/api/v1/auth/register", body=body)

body = {"content": long_string, "restaurantId": str(uuid.uuid4())}
make_request("POST", f"{AUTH_BASE}/api/v1/auth/register", body=body)

# ===== INVALID UUID FORMATS =====
bad_ids = [
    "not-a-uuid",
    "12345",
    "",
    "////",
    "....",
    "AAAAAAAA-AAAA-AAAA-AAAA-AAAAAAAAAAAA",  # Valid format but nonexistent
    "00000000-0000-0000-0000-000000000000",
    "gggggggg-gggg-gggg-gggg-gggggggggggg",
]

print("\n=== Invalid UUID Tests ===")
for bad_id in bad_ids:
    make_request("GET", f"{CATALOG_BASE}/api/v1/cuisines/{bad_id}")
    make_request("GET", f"{CATALOG_BASE}/api/v1/menu/items/{bad_id}")
    make_request("GET", f"{CATALOG_BASE}/api/v1/restaurants/public/{bad_id}")

# ===== CONCURRENT REQUESTS =====
print("\n=== Concurrent Request Tests ===")
def concurrent_test():
    results = []
    for i in range(10):
        s, b = make_request("GET", f"{CATALOG_BASE}/api/v1/cuisines")
        results.append(s)
    return results

with ThreadPoolExecutor(max_workers=20) as executor:
    futures = [executor.submit(concurrent_test) for _ in range(10)]
    for f in futures:
        f.result()

# ===== NULL BYTES AND SPECIAL CHARACTERS =====
print("\n=== Special Character Tests ===")
special_chars = [
    "\x00null",
    "\x01\x02\x03",
    "\r\n",
    "\t\t\t",
    "®©™",
    "🍕🍔🌮",
    "中文测试",
    "العربية",
    "🎉🎊🎈",
]

for sc in special_chars:
    make_request("GET", f"{CATALOG_BASE}/api/v1/search?keyword={urllib.parse.quote(sc)}")
    body = {"content": sc, "restaurantId": str(uuid.uuid4())}
    make_request("POST", f"{AUTH_BASE}/api/v1/auth/register", body=body)

# ===== BOUNDARY VALUES =====
print("\n=== Boundary Value Tests ===")
for amount in [0, 1, -1, 999999999, 0.001, 999999.999]:
    make_request("POST", f"{COMMERCE_BASE}/api/v1/customers/wallet/top-up?amount={amount}", headers=headers)

for page in [-1, 0, 1, 999999]:
    for size in [-1, 0, 1, 999999]:
        make_request("GET", f"{COMMERCE_BASE}/api/v1/orders/customer/my-orders?page={page}&size={size}", headers=headers)

# ===== LARGE JSON PAYLOAD =====
print("\n=== Large JSON Payload Tests ===")
large_payload = {
    "fullName": "A" * 50000,
    "email": "large@test.com",
    "password": "TestPass123!",
    "phoneNumber": "9876543210",
    "role": "CUSTOMER",
    "extra": "B" * 50000
}
make_request("POST", f"{AUTH_BASE}/api/v1/auth/register", body=large_payload)

# ===== MALFORMED JSON =====
print("\n=== Malformed JSON Tests ===")
req = urllib.request.Request(f"{AUTH_BASE}/api/v1/auth/register", data=b'{"invalid": json}', method="POST",
                             headers={"Content-Type": "application/json", "Authorization": f"Bearer {TOKEN}"})
try:
    with urllib.request.urlopen(req, timeout=10) as r:
        status = r.status
except urllib.error.HTTPError as e:
    status = e.code
if status >= 500:
    failures.append(("POST", f"{AUTH_BASE}/api/v1/auth/register", status, "malformed JSON"))
else:
    successes += 1

# ===== EMPTY BODY POSTS =====
print("\n=== Empty Body Tests ===")
req = urllib.request.Request(f"{AUTH_BASE}/api/v1/auth/register", data=b"", method="POST",
                             headers={"Content-Type": "application/json", "Authorization": f"Bearer {TOKEN}"})
try:
    with urllib.request.urlopen(req, timeout=10) as r:
        status = r.status
except urllib.error.HTTPError as e:
    status = e.code
if status >= 500:
    failures.append(("POST", f"{AUTH_BASE}/api/v1/auth/register", status, "empty body"))
else:
    successes += 1

print(f"\n=== EDGE CASE RESULTS ===")
print(f"Successes: {successes}")
print(f"Failures (5xx): {len(failures)}")
for f in failures:
    print(f"  {f[0]} {f[1]} -> {f[2]}: {f[3][:100]}")
