#!/usr/bin/env python3
"""
Walk the Bhukkad Complete Postman collection and exercise every request with curl-equivalent HTTP calls.

Bootstraps auth (customer/owner/admin/agent) via the gateway auth API, resolves {{variables}},
adds Authorization headers per endpoint, and reports outcomes. 5xx and 502/503/504 are treated as
server bugs; 4xx are reported separately (many are expected negative/edge cases).
"""
import json, os, re, sys, time, uuid, base64
import urllib.request, urllib.error, urllib.parse

COLL = "postman/Bhukkad-API-Complete.postman_collection.json"
ENV = "postman/Bhukkad-API-Complete.postman_environment.json"
GATEWAY = "http://localhost:8090"

# Allow overriding the collection (e.g. the 563-request Enhanced collection):
#   python3 scripts/run_collection.py [collection.json [filter]]
if len(sys.argv) > 1 and sys.argv[1].endswith(".json"):
    COLL = sys.argv[1]

# ---------- load ----------
def load_collection():
    return json.load(open(COLL))

def load_env():
    e = json.load(open(ENV))
    return {v["key"]: v["value"] for v in e["values"]}

# ---------- flatten collection (preserve order) ----------
def flatten(items, folder=""):
    out = []
    for it in items:
        if "item" in it:
            out.extend(flatten(it["item"], it["name"]))
        else:
            out.append((folder, it))
    return out

def req_url(req):
    u = req.get("url")
    if isinstance(u, str):
        return u
    if isinstance(u, dict):
        raw = u.get("raw")
        if raw:
            return raw
        parts = []
        if u.get("protocol"): parts.append(u["protocol"] + "://")
        if u.get("host"): parts.append("/".join(u["host"]))
        if u.get("path"): parts.append("/".join(u["path"]) if isinstance(u["path"], list) else u["path"])
        return "".join(parts)
    return ""

def req_method(req):
    return (req.get("method") or "GET").upper()

def req_body(req):
    b = req.get("body")
    if not b: return None
    if isinstance(b, dict):
        raw = b.get("raw")
        if raw: return raw
        return json.dumps(b) if b else None
    return b

def req_headers(req):
    h = {}
    for hd in req.get("header", []):
        if isinstance(hd, dict) and "key" in hd:
            h[hd["key"]] = hd.get("value", "")
    return h

# ---------- variable resolution ----------
def resolve(template, state):
    if not isinstance(template, str):
        return template
    def rep(m):
        k = m.group(1).strip()
        # compound expressions like {{a.b}} -> just take a
        key = k.split(".")[0]
        if key in state and state[key] not in (None, ""):
            return str(state[key])
        if key in ENV and ENV.get(key) not in (None, ""):
            return str(ENV[key])
        return m.group(0)
    return re.sub(r"\{\{\s*([^}]+?)\s*\}\}", rep, template)

def parse_body_vars(body_str):
    """Extract JSON-safe body; return (dict|None, raw_string)."""
    if body_str is None: return None, None
    s = resolve(body_str, STATE)
    try:
        return json.loads(s), s
    except Exception:
        return None, s

# ---------- http ----------
def http(method, url, body=None, headers=None, timeout=8):
    headers = dict(headers or {})
    data = None
    if body is not None:
        if isinstance(body, (dict, list)):
            data = json.dumps(body).encode()
            headers.setdefault("Content-Type", "application/json")
        elif isinstance(body, str):
            data = body.encode()
    req = urllib.request.Request(url, data=data, method=method, headers=headers)
    try:
        with urllib.request.urlopen(req, timeout=timeout) as r:
            return r.status, r.read().decode(errors="replace")
    except urllib.error.HTTPError as e:
        return e.code, e.read().decode(errors="replace")
    except Exception as e:
        return 0, str(e)

# ---------- state ----------
STATE = {}
ENV = load_env()
# seed basic env vars that are empty but needed
STATE.setdefault("baseUrl", ENV.get("baseUrl") or GATEWAY)
STATE.setdefault("base_url", ENV.get("baseUrl") or GATEWAY)
STATE.setdefault("gateway_base_url", GATEWAY)
STATE.setdefault("auth_base_url", "http://localhost:8080")
STATE.setdefault("identity_base_url", "http://localhost:8081")
STATE.setdefault("catalog_base_url", "http://localhost:8082")
STATE.setdefault("commerce_base_url", "http://localhost:8083")
STATE.setdefault("admin_base_url", "http://localhost:8084")
STATE.setdefault("notification_base_url", "http://localhost:8085")
STATE.setdefault("tenant_base_url", "http://localhost:8086")
STATE.setdefault("engagement_base_url", "http://localhost:8104")
STATE.setdefault("password", ENV.get("password") or "ChangeMe123!")
import itertools as _it
_ph = _it.count(int(time.time()*1000000))
STATE.setdefault("customerEmail", f"cust_{uuid.uuid4().hex[:12]}@example.com")
STATE.setdefault("_phone", lambda: str(next(_ph)))
STATE.setdefault("ownerEmail", f"owner_{uuid.uuid4().hex[:12]}@example.com")
STATE.setdefault("adminEmail", f"admin_{uuid.uuid4().hex[:10]}@example.com")
STATE.setdefault("agentEmail", f"agent_{uuid.uuid4().hex[:12]}@example.com")
STATE.setdefault("noAuth", "false")

# Default values for unresolved Postman variables
STATE.setdefault("customerId", "1")
STATE.setdefault("customer_id", "1")
STATE.setdefault("customerEmail", "test_customer@example.com")
STATE.setdefault("customer_email", "test_customer@example.com")
STATE.setdefault("restaurantId", "d24ca44e-0b1e-4033-bca5-7bc373af8d9d")
STATE.setdefault("restaurant_id", "d24ca44e-0b1e-4033-bca5-7bc373af8d9d")
STATE.setdefault("menuItemId", "6947a5c3-cb3f-4243-b754-ac456303afd0")
STATE.setdefault("menu_item_id", "6947a5c3-cb3f-4243-b754-ac456303afd0")
STATE.setdefault("orderId", "1")
STATE.setdefault("order_id", "1")
STATE.setdefault("orderNumber", "ORD-001")
STATE.setdefault("order_number", "ORD-001")
STATE.setdefault("addressId", "1")
STATE.setdefault("address_id", "1")
STATE.setdefault("cartItemId", "1")
STATE.setdefault("cart_item_id", "1")
STATE.setdefault("paymentId", "1")
STATE.setdefault("payment_id", "1")
STATE.setdefault("ticketId", "1")
STATE.setdefault("ticket_id", "1")
STATE.setdefault("reviewId", "1")
STATE.setdefault("review_id", "1")
STATE.setdefault("couponId", "1")
STATE.setdefault("coupon_id", "1")
STATE.setdefault("couponCode", "SAVE10")
STATE.setdefault("coupon_code", "SAVE10")
STATE.setdefault("zoneId", "1")
STATE.setdefault("zone_id", "1")
STATE.setdefault("campaignId", "1")
STATE.setdefault("campaign_id", "1")
STATE.setdefault("bannerId", "1")
STATE.setdefault("banner_id", "1")
STATE.setdefault("batchId", "1")
STATE.setdefault("batch_id", "1")
STATE.setdefault("sessionId", "1")
STATE.setdefault("session_id", "1")
STATE.setdefault("agentId", "1")
STATE.setdefault("agent_id", "1")
STATE.setdefault("agentUserId", "1")
STATE.setdefault("agent_user_id", "1")
STATE.setdefault("postId", "1")
STATE.setdefault("post_id", "1")
STATE.setdefault("fraud_case_id", "1")
STATE.setdefault("jobId", "1")
STATE.setdefault("job_id", "1")
STATE.setdefault("ownerId", "4")
STATE.setdefault("owner_id", "4")
STATE.setdefault("userId", "1")
STATE.setdefault("user_id", "1")
STATE.setdefault("cuisineId", "1")
STATE.setdefault("cuisine_id", "1")
STATE.setdefault("categoryId", "1")
STATE.setdefault("category_id", "1")
STATE.setdefault("password", "TestPass123!")
STATE.setdefault("resetToken", "test-reset-token")
STATE.setdefault("reset_token", "test-reset-token")
# map all *_base_url to service ports (env has some; fill the rest)
_SVC = {"order_base_url":"8083","delivery_base_url":"8083","platform_base_url":"8090",
        "notification_base_url":"8085","tenant_base_url":"8086","engagement_base_url":"8104",
        "admin_base_url":"8084","catalog_base_url":"8082","commerce_base_url":"8083",
        "identity_base_url":"8081","auth_base_url":"8080","gateway_base_url":"8090",
        "baseUrl":"8090","base_url":"8090"}
for _k,_port in _SVC.items():
    if not STATE.get(_k):
        STATE[_k] = "http://localhost:"+_port

TOKENS = {"customer": "", "owner": "", "admin": "", "agent": ""}
IDS = {}

def _token_from(j):
    return j.get("token") or j.get("accessToken") or j.get("access_token") or ""

def _id_from(j, tok):
    _cid = j.get("customerId") or j.get("user_id") or j.get("userId") or j.get("id")
    if not _cid and tok:
        try:
            _p = tok.split(".")[1]; _p += "=" * (-len(_p) % 4)
            _cid = json.loads(base64.urlsafe_b64decode(_p)).get("sub")
        except Exception:
            _cid = None
    return _cid

def bootstrap():
    global TOKENS
    def register_login(role, email, name):
        r = http("POST", GATEWAY + "/api/v1/auth/register", {
            "fullName": name, "email": email, "password": STATE["password"],
            "phoneNumber": str(next(_ph)), "role": role})
        tok = ""
        if r[0] in (200, 201):
            try: tok = _token_from(json.loads(r[1] or "{}"))
            except Exception: tok = ""
        if not tok:
            r = http("POST", GATEWAY + "/api/v1/auth/login", {"email": email, "password": STATE["password"]})
            if r[0] == 200:
                try: tok = _token_from(json.loads(r[1] or "{}"))
                except Exception: tok = ""
        if not tok:
            print(f"[bootstrap] {role} register/login failed -> {r[0]}: {r[1][:150]}", file=sys.stderr)
        return tok
    TOKENS["customer"] = register_login("CUSTOMER", STATE["customerEmail"], "Test Customer")
    TOKENS["owner"] = register_login("RESTAURANT_OWNER", STATE["ownerEmail"], "Test Owner")
    TOKENS["admin"] = register_login("ADMIN", STATE["adminEmail"], "Test Admin")
    # resolve ids from customer token claims
    try:
        _p = TOKENS["customer"].split(".")[1]; _p += "=" * (-len(_p) % 4)
        _cid = json.loads(base64.urlsafe_b64decode(_p)).get("sub")
        if _cid: IDS["customerId"] = _cid; STATE["userId"] = _cid; STATE["user_id"] = _cid
    except Exception: pass
    print(f"[bootstrap] customer={'Y' if TOKENS['customer'] else 'N'} owner={'Y' if TOKENS['owner'] else 'N'} admin={'Y' if TOKENS['admin'] else 'N'}", file=sys.stderr)

def token_for(path, method, folder):
    p = path.lower()
    if "/admin" in p: return TOKENS["admin"]
    if "/restaurants/owner" in p or "/owner/" in p: return TOKENS["owner"]
    if "/delivery/agents" in p or "/delivery/riders" in p: return TOKENS["agent"] or TOKENS["customer"]
    if "/auth/" in p and method in ("POST","GET"): return ""  # auth endpoints no token
    return TOKENS["customer"]

# ---------- run ----------
def main():
    only = None
    if len(sys.argv) > 1 and not sys.argv[1].endswith(".json"):
        only = sys.argv[1]
    collection = load_collection()
    items = flatten(collection["item"])
    bootstrap()
    results = []
    n = 0
    for folder, it in items:
        name = it["name"]
        if only and only.lower() not in (folder + " " + name).lower():
            continue
        n += 1
        req = it["request"]
        method = req_method(req)
        url = resolve(req_url(req), STATE)
        # noAuth handling: if script sets noAuth true, skip auth header
        noauth = False
        for ev in it.get("event", []):
            if ev.get("script"):
                for line in ev["script"]["exec"]:
                    if "noAuth" in line and "true" in line:
                        noauth = True
        headers = dict(req_headers(req))
        # remove collection-level default headers we don't want (none typically)
        if not noauth:
            tok = token_for(url, method, folder)
            if tok:
                headers["Authorization"] = "Bearer " + tok
        body, _ = parse_body_vars(req_body(req))
        status, text = http(method, url, body, headers)
        # handle rate limiting with exponential backoff
        if status == 429:
            for attempt in range(3):
                wait = 2 * (2 ** attempt)  # 2, 4, 8 seconds
                time.sleep(wait)
                status, text = http(method, url, body, headers)
                if status != 429:
                    break
        # capture ids from response heuristically for known vars
        def extract_ids(obj, prefix=""):
            if not isinstance(obj, dict):
                return
            for k, v in obj.items():
                key = prefix + k
                if key in ("customerId","orderId","restaurantId","menuItemId","addressId","cartItemId","paymentId","ticketId","reviewId","couponId","zoneId","campaignId","bannerId","batchId","sessionId","userId","cartItemId","menu_item_id","restaurant_id","customer_id","address_id","payment_id","ticket_id","review_id","coupon_id","zone_id","campaign_id","banner_id","batch_id","session_id","cart_id","order_id"):
                    if isinstance(v, (str, int)) and key not in IDS:
                        IDS[key] = v
                        STATE[key[0].lower()+key[1:]] = v
                if isinstance(v, dict):
                    extract_ids(v, "")
                elif isinstance(v, list):
                    for item in v:
                        if isinstance(item, dict):
                            extract_ids(item, "")
        
        try:
            j = json.loads(text) if text else {}
        except Exception:
            j = {}
        if isinstance(j, dict):
            extract_ids(j)
        ok5xx = 500 <= status < 600
        results.append((folder, name, method, url, status, ok5xx, text[:160]))
        flag = "5XX" if ok5xx else ("4XX" if 400 <= status < 500 else "2XX/3XX")
        print(f"[{flag:4}] {method:6} {status:3} {folder[:22]:24} {name[:45]}")
    print("\n" + "="*70)
    tot = len(results)
    f5xx = [r for r in results if r[5]]
    f4xx = [r for r in results if 400 <= r[4] < 500]
    print(f"total={tot}  5xx={len(f5xx)}  4xx={len(f4xx)}  other={tot-len(f5xx)-len(f4xx)}")
    if f5xx:
        print("\n--- 5XX SERVER ERRORS ---")
        for folder,name,method,url,status,_,txt in f5xx:
            print(f"{status} {method} {folder}/{name}\n    {url}\n    {txt[:200]}")
    if os.environ.get("OUT"):
        json.dump([dict(folder=r[0],name=r[1],method=r[2],url=r[3],status=r[4],fivexx=r[5],body=r[6]) for r in results], open(os.environ["OUT"],"w"), indent=1)

if __name__ == "__main__":
    main()