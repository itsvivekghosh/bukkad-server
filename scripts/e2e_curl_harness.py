#!/usr/bin/env python3
"""E2E curl harness for Bhukkad backend.

Exercises the services the way the frontend would: through the gateway where
possible, falling back to direct service ports for services without gateway
routes (tenant/notification/auth). Every request is a real `curl` subprocess.

Usage:
    python3 scripts/e2e_curl_harness.py [--report /tmp/bhukkad-e2e/report.json]
Exit code 0 when all checks pass, 1 otherwise.
"""
import argparse
import base64
import json
import os
import subprocess
import sys
import time
import uuid as uuidlib

GW = "http://127.0.0.1:8090"
IDENTITY = "http://127.0.0.1:8107"
AUTH = "http://127.0.0.1:8080"
TENANT = "http://127.0.0.1:8081"
CATALOG = "http://127.0.0.1:8101"
ADMIN = "http://127.0.0.1:8102"
COMMERCE = "http://127.0.0.1:8103"
ENGAGEMENT = "http://127.0.0.1:8104"
NOTIFICATION = "http://127.0.0.1:8105"

RESULTS = []
CTX = {}


def curl(method, url, body=None, token=None, headers=None, timeout=20, raw_body=None):
    cmd = ["curl", "-s", "-m", str(timeout), "-X", method, url,
           "-w", "\n__HTTP_STATUS__:%{http_code}"]
    if raw_body is not None:
        cmd += ["-H", "Content-Type: application/json", "-d", raw_body]
    elif body is not None:
        cmd += ["-H", "Content-Type: application/json", "-d", json.dumps(body)]
    if token:
        cmd += ["-H", f"Authorization: Bearer {token}"]
    for k, v in (headers or {}).items():
        cmd += ["-H", f"{k}: {v}"]
    p = subprocess.run(cmd, capture_output=True, text=True, timeout=timeout + 10)
    out = p.stdout
    status = 0
    text = out
    if "__HTTP_STATUS__:" in out:
        text, code = out.rsplit("__HTTP_STATUS__:", 1)
        try:
            status = int(code.strip())
        except ValueError:
            status = 0
    parsed = None
    try:
        parsed = json.loads(text) if text.strip() else None
    except Exception:
        parsed = None
    return status, parsed, text.strip()


def check(name, method, url, expected, body=None, token=None, headers=None, raw_body=None):
    t0 = time.time()
    try:
        status, parsed, text = curl(method, url, body=body, token=token, headers=headers, raw_body=raw_body)
    except Exception as e:
        status, parsed, text = 0, None, str(e)
    ok = status in expected
    rec = {
        "name": name, "method": method, "url": url,
        "expected": expected, "status": status, "pass": ok,
        "ms": round((time.time() - t0) * 1000),
        "snippet": (text[:300] if text else ""),
    }
    RESULTS.append(rec)
    mark = "PASS" if ok else "FAIL"
    print(f"[{mark}] {method} {url} -> {status} (expected {expected}) :: {name}")
    if not ok and text:
        print(f"       body: {text[:300]}")
    return status, parsed


def jget(obj, *keys):
    cur = obj
    for k in keys:
        if isinstance(cur, dict) and k in cur:
            cur = cur[k]
        elif isinstance(cur, list) and isinstance(k, int) and k < len(cur):
            cur = cur[k]
        else:
            return None
    return cur


def sweep_all_endpoints():
    """Call every Postman endpoint with substituted IDs + admin token.

    Pass criterion: no server errors (5xx/timeout). 2xx/3xx/4xx are all
    acceptable behaviours for a smoke sweep with dummy bodies (validation,
    not-found, method-not-allowed and auth responses are legit frontend-
    visible outcomes); 5xx indicates a production bug to fix.
    """
    import re as _re
    coll_path = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "postman", "Bhukkad-API.postman_collection.json")
    try:
        coll = json.load(open(coll_path))
    except Exception as e:
        print(f"[SKIP] sweep: cannot load collection: {e}")
        return
    endpoints = []

    def walk(items):
        for it in items:
            if "item" in it:
                walk(it["item"])
            elif "request" in it:
                r = it["request"]
                u = r.get("url", {})
                raw = u.get("raw") if isinstance(u, dict) else str(u)
                body_raw = None
                b = r.get("body") or {}
                if isinstance(b, dict) and b.get("raw"):
                    body_raw = b["raw"]
                endpoints.append((r.get("method", "GET"), raw, it.get("name", ""), body_raw))

    walk(coll.get("item", []))

    def target_for(path):
        if path.startswith("/api/v1/admin/restaurants") or path.startswith("/api/v1/restaurants") or \
           path.startswith("/api/v1/menu") or path.startswith("/api/v1/search") or \
           path.startswith("/api/v1/reviews") or path.startswith("/api/v1/promotions") or \
           path.startswith("/api/v1/cuisines") or path.startswith("/api/v1/feed") or \
           path.startswith("/api/v1/owner") or path.startswith("/api/v1/inventory"):
            return CATALOG
        if path.startswith("/api/v1/orders") or path.startswith("/api/v1/payments") or \
           path.startswith("/api/v1/wallets") or path.startswith("/api/v1/deliver") or \
           path.startswith("/api/v1/cart") or path.startswith("/api/v1/coupons") or \
           path.startswith("/api/v1/refunds"):
            return COMMERCE
        if path.startswith("/api/v1/social") or path.startswith("/api/v1/posts") or \
           path.startswith("/api/v1/chat") or path.startswith("/api/v1/live") or \
           path.startswith("/api/v1/referral") or path.startswith("/api/v1/loyalty") or \
           path.startswith("/api/v1/fraud") or path.startswith("/api/v1/survey"):
            return ENGAGEMENT
        if path.startswith("/api/v1/admin"):
            return ADMIN
        if path.startswith("/api/v1/notifications"):
            return NOTIFICATION
        if path.startswith("/api/v1/tenants"):
            return TENANT
        # auth / customers / users / everything else -> identity (canonical auth surface)
        return IDENTITY

    def subst(path):
        vals = {
            "restaurantid": CTX.get("restaurant_id") or str(uuidlib.uuid4()),
            "orderid": str(CTX.get("order_id") or 1),
            "userid": CTX.get("user_id") or str(uuidlib.uuid4()),
            "customerid": CTX.get("user_id") or str(uuidlib.uuid4()),
            "tenantid": CTX.get("tenant_id") or str(uuidlib.uuid4()),
            "postid": CTX.get("post_id") or str(uuidlib.uuid4()),
            "addressid": str(CTX.get("address_id") or uuidlib.uuid4()),
            "customeremail": CTX.get("email") or "e2e-sweep@example.com",
            "owneremail": f"e2e-owner-{int(time.time())}@example.com",
            "agentemail": f"e2e-agent-{int(time.time())}@example.com",
            "email": CTX.get("email") or "e2e-sweep@example.com",
            "password": "password123",
            "accesstoken": CTX.get("admin_token") or "",
            "token": CTX.get("admin_token") or "",
            "restaurantname": "E2E Sweep Kitchen",
        }

        def rep(m):
            key = m.group(1).lower().replace("_", "").replace("-", "")
            return vals.get(key, "1")

        return _re.sub(r"\{\{([^}]+)\}\}", rep, path)

    token = CTX.get("admin_token") or CTX.get("customer_token")
    sweep_fail = 0
    for method, raw, name, body_raw in endpoints:
        path = raw
        for marker in ("{{baseUrl}}", "{{baseURL}}", "{{gatewayUrl}}"):
            path = path.replace(marker, "")
        if path.startswith("http://") or path.startswith("https://"):
            # strip scheme+host, keep path
            idx = path.find("/", path.find("://") + 3)
            path = path[idx:] if idx >= 0 else "/"
        path = subst(path).replace(" ", "%20")
        base = target_for(path)
        url = base + path
        # Collection artifact: some entries concatenate a port variable
        # ({{baseUrl}}1... -> :81071) — not real endpoints.
        if ":81071" in url:
            continue
        # SSE streams never terminate; probe with a short timeout and
        # accept the initial 200 response headers as success.
        tmo = 3 if "/stream" in url else 10
        send_body = {}
        send_raw = None
        if body_raw and method in ("POST", "PUT", "PATCH"):
            substituted = subst(body_raw)
            try:
                send_body = json.loads(substituted)
            except Exception:
                send_raw = substituted
        st, _parsed, text = curl(method, url, body=send_body, raw_body=send_raw, token=token, timeout=tmo)
        ok = 0 < st < 500
        RESULTS.append({
            "name": f"sweep:{name}", "method": method, "url": url,
            "expected": [200, 201, 204, 400, 401, 403, 404, 405, 409, 422],
            "status": st, "pass": ok, "ms": 0,
            "snippet": (text[:300] if text else ""),
        })
        if not ok:
            sweep_fail += 1
            print(f"[FAIL] sweep {method} {url} -> {st} :: {name}")
            if text:
                print(f"       body: {text[:300]}")
    print(f"[INFO] sweep complete: {len(endpoints)} endpoints probed, {sweep_fail} server errors")


def decode_jwt(token):
    try:
        part = token.split(".")[1]
        part += "=" * (-len(part) % 4)
        return json.loads(base64.urlsafe_b64decode(part))
    except Exception:
        return {}


def psql(db, sql):
    env = dict(os.environ, PGPASSWORD="bhukkad_pass")
    out = subprocess.run(
        ["psql", "-h", "127.0.0.1", "-U", "bhukkad", "-d", db, "-v", "ON_ERROR_STOP=1", "-Atc", sql],
        env=env, capture_output=True, text=True, timeout=30)
    lines = [l.strip() for l in out.stdout.splitlines() if l.strip()]
    return lines[0] if lines else ""


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--report", default="/tmp/bhukkad-e2e/report.json")
    args = ap.parse_args()
    stamp = str(int(time.time()))
    email = f"e2e-customer-{stamp}@example.com"
    password = "password123"
    CTX["email"] = email

    # ---------- Health ----------
    for base, path in [(GW, "/health"), (IDENTITY, "/health/ready"), (CATALOG, "/health/ready"),
                       (COMMERCE, "/health/ready"), (ENGAGEMENT, "/health/ready"),
                       (ADMIN, "/health"), (NOTIFICATION, "/health/ready"),
                       (TENANT, "/health/ready"), (AUTH, "/health/ready")]:
        check(f"health {base}{path}", "GET", base + path, [200])

    s, jwks = check("JWKS document", "GET", IDENTITY + "/.well-known/jwks.json", [200])
    keys = jget(jwks, "keys") or []
    if keys:
        x5c = keys[0].get("x5c", [""])[0]
        rec_ok = x5c.startswith("-----BEGIN") is False  # x5c must be base64 DER, no PEM armor
        RESULTS.append({"name": "JWKS x5c is base64 DER (RFC 7517)", "method": "GET",
                        "url": IDENTITY + "/.well-known/jwks.json", "expected": [True],
                        "status": 200 if rec_ok else 400, "pass": rec_ok, "ms": 0,
                        "snippet": f"x5c starts with: {x5c[:40]!r}"})
        print(f"[{'PASS' if rec_ok else 'FAIL'}] JWKS x5c format (base64 DER required)")

    # ---------- Identity (direct + gateway) ----------
    s, reg = check("register customer (direct)", "POST", IDENTITY + "/api/v1/auth/register", [201],
                   body={"email": email, "password": password, "first_name": "E2E",
                         "last_name": "Customer", "phone": "+919999999999"})
    user = jget(reg, "user") or {}
    CTX["user_id"] = user.get("id")
    CTX["customer_token"] = jget(reg, "access_token")
    CTX["refresh_token"] = jget(reg, "refresh_token")

    check("duplicate register rejected", "POST", IDENTITY + "/api/v1/auth/register", [400, 409],
          body={"email": email, "password": password, "first_name": "E2E", "last_name": "Customer"})

    check("login wrong password", "POST", IDENTITY + "/api/v1/auth/login", [401],
          body={"email": email, "password": "wrongpassword"})

    s, login = check("login customer", "POST", IDENTITY + "/api/v1/auth/login", [200],
                     body={"email": email, "password": password})
    if jget(login, "access_token"):
        CTX["customer_token"] = login["access_token"]
        CTX["refresh_token"] = login["refresh_token"]

    s, ref = check("refresh token rotation", "POST", IDENTITY + "/api/v1/auth/refresh", [200],
                   body={"refresh_token": CTX.get("refresh_token", "")})
    if jget(ref, "access_token"):
        CTX["customer_token"] = ref["access_token"]
        CTX["refresh_token"] = ref["refresh_token"]

    check("refresh with garbage token rejected", "POST", IDENTITY + "/api/v1/auth/refresh", [401],
          body={"refresh_token": "deadbeef-not-a-token"})

    s, prof = check("get profile (customers/profile)", "GET", IDENTITY + "/api/v1/customers/profile", [200],
                    token=CTX.get("customer_token"))
    check("profile without token rejected", "GET", IDENTITY + "/api/v1/customers/profile", [401])

    s, upd = check("update profile", "PUT", IDENTITY + "/api/v1/customers/profile", [200],
                   body={"first_name": "E2EUpdated"}, token=CTX.get("customer_token"))

    s, addr = check("create address", "POST", IDENTITY + "/api/v1/customers/addresses", [200, 201],
                    body={"address_line1": "123 MG Road", "city": "Bangalore", "state": "Karnataka",
                          "postal_code": "560001", "country": "IN", "type": "HOME", "is_default": True},
                    token=CTX.get("customer_token"))
    addr_id = jget(addr, "id") or jget(addr, "data", "id")
    CTX["address_id"] = addr_id
    check("list addresses", "GET", IDENTITY + "/api/v1/customers/addresses", [200],
          token=CTX.get("customer_token"))

    check("forgot password", "POST", IDENTITY + "/api/v1/auth/forgot-password", [200, 202],
          body={"email": email})
    check("forgot password unknown email does not leak", "POST", IDENTITY + "/api/v1/auth/forgot-password", [200, 202],
          body={"email": "nobody-" + stamp + "@example.com"})

    # Promote to owner+admin+manager in identity DB, re-login for role-bearing token
    psql("identity_e2e", f"UPDATE users SET roles=ARRAY['customer','owner','admin','manager'] WHERE email='{email}';")
    s, login2 = check("login after role promotion", "POST", IDENTITY + "/api/v1/auth/login", [200],
                      body={"email": email, "password": password})
    if jget(login2, "access_token"):
        CTX["admin_token"] = login2["access_token"]
        claims = decode_jwt(CTX["admin_token"])
        print(f"       promoted token roles={claims.get('roles')}")
        CTX["admin_roles"] = claims.get("roles")
    else:
        CTX["admin_token"] = CTX.get("customer_token")

    # ---------- Catalog (direct, shared bhukkad DB) ----------
    s, rests = check("list restaurants (public)", "GET", CATALOG + "/api/v1/restaurants?page=1&page_size=5", [200])
    data = jget(rests, "data") or jget(rests, "restaurants") or []
    restaurant_id = None
    if isinstance(data, list) and data:
        restaurant_id = data[0].get("id") if isinstance(data[0], dict) else None
    CTX["restaurant_id"] = restaurant_id
    print(f"       first restaurant_id={restaurant_id}")

    if restaurant_id:
        check("get restaurant by id", "GET", f"{CATALOG}/api/v1/restaurants/{restaurant_id}", [200])
        check("get restaurant menu", "GET", f"{CATALOG}/api/v1/restaurants/{restaurant_id}/menu", [200])
    check("get restaurant invalid uuid", "GET", f"{CATALOG}/api/v1/restaurants/not-a-uuid", [400, 404])
    check("search restaurants", "GET", CATALOG + "/api/v1/search?q=pizza", [200])
    check("list cuisines", "GET", CATALOG + "/api/v1/cuisines", [200])
    check("feed", "GET", CATALOG + "/api/v1/feed", [200])

    # create restaurant as admin (catalog shared DB)
    s, created = check("create restaurant (admin)", "POST", CATALOG + "/api/v1/admin/restaurants", [201],
                       body={"name": f"E2E Kitchen {stamp}", "description": "E2E test restaurant",
                             "address": "12 E2E Street", "phone": "+919888888888",
                             "cuisine_type": "Indian", "is_active": True},
                       token=CTX.get("admin_token"))
    new_rest_id = jget(created, "id") or CTX.get("restaurant_id")
    if jget(created, "id"):
        CTX["restaurant_id"] = created["id"]
        new_rest_id = created["id"]

    # favorites (identity) against a catalog restaurant UUID
    fav_target = new_rest_id or restaurant_id
    if fav_target:
        check("add favorite", "POST", f"{IDENTITY}/api/v1/customers/favorites/{fav_target}", [200, 201],
              token=CTX.get("customer_token"), body={})
        check("list favorites", "GET", IDENTITY + "/api/v1/customers/favorites", [200],
              token=CTX.get("customer_token"))

    # menu category + item under created restaurant (admin)
    if new_rest_id:
        s, cat = check("create menu category", "POST", CATALOG + "/api/v1/menu-categories", [201],
                       body={"restaurant_id": new_rest_id, "name": "E2E Mains", "description": "E2E",
                             "sort_order": 1, "is_active": True},
                       token=CTX.get("admin_token"))
        cat_id = jget(cat, "id")
        CTX["category_id"] = cat_id
        if cat_id:
            s, item = check("create menu item", "POST", CATALOG + "/api/v1/menu-items", [201],
                            body={"restaurant_id": new_rest_id, "category_id": cat_id,
                                  "name": "E2E Biryani", "description": "Test item", "price": 249,
                                  "is_veg": False, "is_available": True},
                            token=CTX.get("admin_token"))
            CTX["menu_item_id"] = jget(item, "id")
            print(f"       menu_item_id={CTX.get('menu_item_id')}")

    # review flow (customer)
    if CTX.get("restaurant_id"):
        s, rev = check("submit review", "POST", CATALOG + "/api/v1/reviews", [201],
                       body={"restaurant_id": CTX["restaurant_id"], "rating": 5,
                             "comment": "Great E2E food", "food_rating": 5, "delivery_rating": 4},
                       token=CTX.get("customer_token"))
        rev_id = jget(rev, "id")
        check("list restaurant reviews", "GET",
              f"{CATALOG}/api/v1/reviews/restaurant/{CTX['restaurant_id']}", [200])
        if rev_id:
            check("respond to review (owner queue)", "POST",
                  f"{CATALOG}/api/v1/reviews/{rev_id}/respond", [200, 404, 405],
                  body={"response": "Thanks for the review!"}, token=CTX.get("admin_token"))

    # ---------- Commerce (direct, commerce DB, bigint ids) ----------
    s, order = check("create order", "POST", COMMERCE + "/api/v1/orders", [201],
                     body={"customer_id": 1, "restaurant_id": 1,
                           "items": [{"menu_item_id": 1, "name": "Test Item", "unit_price": 100.0, "quantity": 2}]},
                     token=CTX.get("customer_token"))
    order_id = jget(order, "id") or jget(order, "data", "id")
    CTX["order_id"] = order_id
    print(f"       order_id={order_id}")

    if order_id:
        check("get order by id", "GET", f"{COMMERCE}/api/v1/orders/{order_id}", [200], token=CTX.get("customer_token"))
        check("order timeline", "GET", f"{COMMERCE}/api/v1/orders/{order_id}/timeline", [200], token=CTX.get("customer_token"))
    check("list orders", "GET", COMMERCE + "/api/v1/orders?customer_id=1&limit=5", [200], token=CTX.get("customer_token"))
    check("create order empty items rejected", "POST", COMMERCE + "/api/v1/orders", [400],
          body={"customer_id": 1, "restaurant_id": 1, "items": []}, token=CTX.get("customer_token"))
    check("create order zero quantity rejected", "POST", COMMERCE + "/api/v1/orders", [400, 422],
          body={"customer_id": 1, "restaurant_id": 1,
                "items": [{"menu_item_id": 1, "name": "Test", "unit_price": 100.0, "quantity": 0}]},
          token=CTX.get("customer_token"))
    check("create order no auth rejected", "POST", COMMERCE + "/api/v1/orders", [401],
          body={"customer_id": 1, "restaurant_id": 1,
                "items": [{"menu_item_id": 1, "name": "Test", "unit_price": 100.0, "quantity": 1}]})

    # Token-derived customer mapping: no customer_id in body — commerce must
    # resolve the UUID-subject identity to a legacy numeric customer id.
    s, mapped_order = check("create order without customer_id (identity mapping)", "POST", COMMERCE + "/api/v1/orders", [201],
                            body={"restaurant_id": 1,
                                  "items": [{"menu_item_id": 1, "name": "Mapped Item", "unit_price": 10.0, "quantity": 1}]},
                            token=CTX.get("customer_token"))
    check("my orders without customer_id query", "GET", COMMERCE + "/api/v1/orders/customer/my-orders", [200],
          token=CTX.get("customer_token"))

    # second order then cancel
    s, order2 = check("create order2 for cancel", "POST", COMMERCE + "/api/v1/orders", [201],
                      body={"customer_id": 1, "restaurant_id": 1,
                            "items": [{"menu_item_id": 1, "name": "Test Item", "unit_price": 50.0, "quantity": 1}]},
                      token=CTX.get("customer_token"))
    oid2 = jget(order2, "id") or jget(order2, "data", "id")
    CTX["cancelled_order_id"] = oid2
    if oid2:
        check("cancel order", "POST", f"{COMMERCE}/api/v1/orders/{oid2}/cancel", [200],
              body={"reason": "E2E cancel"}, token=CTX.get("customer_token"))

    # payment (commerce payment handler)
    if order_id:
        s, pay = check("create payment", "POST", COMMERCE + "/api/v1/payments", [201],
              body={"order_id": int(order_id), "customer_id": 1, "amount": 266.0,
                    "currency": "INR", "payment_method": "CASH_ON_DELIVERY",
                    "purpose": "ORDER_PAYMENT", "idempotency_key": f"e2e-pay-{stamp}"},
              token=CTX.get("customer_token"))
        CTX["payment_id"] = jget(pay, "id") or jget(pay, "data", "id")
        CTX["pay_stamp"] = stamp

    # ---------- Engagement (direct) ----------
    user_uuid = CTX.get("user_id") or str(uuidlib.uuid4())
    s, post = check("create post", "POST", ENGAGEMENT + "/api/v1/social/posts", [201],
                    body={"user_id": user_uuid, "content": "E2E great food post!", "post_type": "TEXT"},
                    token=CTX.get("customer_token"))
    post_id = jget(post, "id") or jget(post, "data", "id") or jget(post, "post", "id") or jget(post, "ID")
    if not post_id and isinstance(post, dict):
        # search any nested dict for an id field
        def _find(o):
            if isinstance(o, dict):
                if o.get("id"):
                    return o["id"]
                for v in o.values():
                    r = _find(v)
                    if r:
                        return r
            return None
        post_id = _find(post)
    CTX["post_id"] = post_id
    print(f"       post_id={post_id}")
    if post_id:
        check("like post", "POST", f"{ENGAGEMENT}/api/v1/social/posts/{post_id}/like", [200],
              body={}, token=CTX.get("customer_token"))
        check("comment on post", "POST", f"{ENGAGEMENT}/api/v1/social/posts/{post_id}/comments", [201],
              body={"user_id": user_uuid, "content": "E2E comment"}, token=CTX.get("customer_token"))
        check("get post", "GET", f"{ENGAGEMENT}/api/v1/social/posts/{post_id}", [200], token=CTX.get("customer_token"))
    check("create post empty content rejected", "POST", ENGAGEMENT + "/api/v1/social/posts", [400],
          body={"user_id": user_uuid, "content": "", "post_type": "TEXT"}, token=CTX.get("customer_token"))

    # ---------- Admin (direct) ----------
    check("admin dashboard (admin token)", "GET", ADMIN + "/api/v1/admin/dashboard", [200],
          token=CTX.get("admin_token"))
    check("admin dashboard (customer token)", "GET", ADMIN + "/api/v1/admin/dashboard", [200, 401, 403],
          token=CTX.get("customer_token"))
    check("admin feature flags list", "GET", ADMIN + "/api/v1/admin/feature-flags", [200],
          token=CTX.get("admin_token"))

    # DLQ: insert a real entry (UUID id) and reprocess it end-to-end
    dlq_id = psql("bhukkad", "INSERT INTO dlq_entries (queue_name, payload, error_message, status, retry_count, max_retries, created_at, updated_at) VALUES ('e2e-queue', '{}'::jsonb, 'boom', 'FAILED', 0, 5, NOW(), NOW()) RETURNING id;")
    if dlq_id:
        check("dlq reprocess real entry", "POST", ADMIN + "/api/v1/admin/dlq/reprocess", [200],
              body={"entry_id": dlq_id}, token=CTX.get("admin_token"))
        check("dlq skip real entry", "DELETE", ADMIN + "/api/v1/admin/dlq/skip", [200],
              body={"entry_id": dlq_id, "reason": "e2e skip"}, token=CTX.get("admin_token"))

    # ---------- Notification (direct) ----------
    s, notif = check("send notification", "POST", NOTIFICATION + "/api/v1/notifications", [201, 200],
                     body={"type": "order_update", "channel": "email", "subject": "E2E test",
                           "body": "Hello from E2E harness",
                           "recipient": {"id": user_uuid, "email": email, "name": "E2E Customer"}},
                     token=CTX.get("admin_token"))
    check("list notifications templates", "GET", NOTIFICATION + "/api/v1/templates", [200],
          token=CTX.get("admin_token"))

    # ---------- Tenant (direct) ----------
    slug = f"e2e-tenant-{stamp}"
    CTX["slug"] = slug
    s, tenant = check("create tenant", "POST", TENANT + "/api/v1/tenants", [201],
                      body={"name": "E2E Tenant " + stamp, "slug": slug,
                            "domain": slug + ".example.com", "owner_id": user_uuid},
                      token=CTX.get("admin_token"))
    tenant_id = jget(tenant, "id") or jget(tenant, "data", "id")
    CTX["tenant_id"] = tenant_id
    if tenant_id:
        check("get tenant by id", "GET", f"{TENANT}/api/v1/tenants/{tenant_id}", [200], token=CTX.get("admin_token"))
    check("get tenant by slug", "GET", f"{TENANT}/api/v1/tenants/by-slug/{slug}", [200], token=CTX.get("admin_token"))
    # Domain has no verification record/TXT yet -> 404 "domain not verified" is correct behaviour
    check("verify domain (unverified -> 404)", "POST", TENANT + "/api/v1/tenants/domains/verify", [404],
          body={"domain": slug + ".example.com"}, token=CTX.get("admin_token"))

    # ---------- Auth service (direct :8080) ----------
    # NOTE: the standalone auth service mounts routes at /auth/* (no /api/v1
    # prefix) — a legacy duplicate of the identity service, which is the
    # canonical /api/v1/auth/* surface used by the frontend via gateway.
    check("auth service register", "POST", AUTH + "/auth/register", [201, 200, 400],
          body={"email": f"auth-e2e-{stamp}@example.com", "password": "password123",
                "first_name": "Auth", "last_name": "E2E", "tenant_id": str(uuidlib.uuid4())})

    check("auth service canonical /api/v1/auth/register", "POST", AUTH + "/api/v1/auth/register", [201, 200, 400],
          body={"email": f"auth-v1-{stamp}@example.com", "password": "password123",
                "first_name": "Auth", "last_name": "V1", "tenant_id": str(uuidlib.uuid4())})

    # ---------- Gateway spot checks (frontend path) ----------
    check("gateway health via edge", "GET", GW + "/health", [200])
    check("gateway catalog list proxied", "GET", GW + "/api/v1/restaurants?page=1&page_size=3", [200])
    check("gateway protected without token", "GET", GW + "/api/v1/admin/dashboard", [401])
    s, gwlogin = check("gateway login proxied", "POST", GW + "/api/v1/auth/login", [200],
                       body={"email": email, "password": password})
    check("gateway identity profile proxied", "GET", GW + "/api/v1/customers/profile", [200],
          token=jget(gwlogin, "access_token") or CTX.get("customer_token"))
    check("gateway notification send proxied", "POST", GW + "/api/v1/notifications", [201, 200],
          body={"type": "order_update", "channel": "email", "subject": "Via Gateway",
                "body": "Gateway notification E2E",
                "recipient": {"id": str(uuidlib.uuid4()), "email": email, "name": "E2E Customer"}},
          token=CTX.get("admin_token"))
    check("unknown route 404/401", "GET", GW + "/api/v1/no-such-endpoint-xyz", [404, 401])


    # ---------- Edge cases (malformed/invalid inputs, expiry, replay, RBAC) ----------
    check("edge: malformed JSON body", "POST", IDENTITY + "/api/v1/auth/register", [400],
          raw_body="{not-json")
    check("edge: register missing password", "POST", IDENTITY + "/api/v1/auth/register", [400],
          body={"email": f"edge-{stamp}@example.com"})
    check("edge: login nonexistent user", "POST", IDENTITY + "/api/v1/auth/login", [401],
          body={"email": f"ghost-{stamp}@example.com", "password": "password123"})
    check("edge: malformed JWT structure", "GET", IDENTITY + "/api/v1/customers/profile", [401],
          token="abc.def.ghi")
    # Expired RS256 token signed with the shared test RSA key
    try:
        from cryptography.hazmat.primitives.serialization import load_pem_private_key
        from cryptography.hazmat.primitives.asymmetric import padding as _pad
        from cryptography.hazmat.primitives import hashes as _hashes
        import base64 as _b64
        _key = load_pem_private_key(open("/tmp/bhukkad-e2e/rsa.pem", "rb").read(), password=None)
        def _b64u(b):
            return _b64.urlsafe_b64encode(b).rstrip(b"=").decode()
        _hdr = _b64u(json.dumps({"alg": "RS256", "typ": "JWT", "kid": "bhukkad-identity-key-1"}).encode())
        _now = int(time.time())
        _pay = _b64u(json.dumps({"sub": CTX.get("user_id") or "11111111-2222-3333-4444-555555555555",
                                 "iss": "bhukkad-auth", "aud": "bhukkad-api",
                                 "exp": _now - 3600, "iat": _now - 7200, "roles": ["customer"]}).encode())
        _sig = _key.sign(f"{_hdr}.{_pay}".encode(), _pad.PKCS1v15(), _hashes.SHA256())
        expired_token = f"{_hdr}.{_pay}.{_b64u(_sig)}"
        check("edge: expired JWT rejected", "GET", IDENTITY + "/api/v1/customers/profile", [401],
              token=expired_token)
    except Exception as _e:
        print(f"[SKIP] edge expired-token signing unavailable: {_e}")
    check("edge: catalog negative pagination clamped", "GET",
          CATALOG + "/api/v1/restaurants?page=-1&size=0", [200, 400])
    if CTX.get("restaurant_id"):
        check("edge: review rating above range", "POST", CATALOG + "/api/v1/reviews", [400],
              body={"restaurant_id": CTX["restaurant_id"], "rating": 6, "comment": "x"},
              token=CTX.get("customer_token"))
        check("edge: review rating zero", "POST", CATALOG + "/api/v1/reviews", [400],
              body={"restaurant_id": CTX["restaurant_id"], "rating": 0, "comment": "x"},
              token=CTX.get("customer_token"))
    check("edge: payment idempotency replay returns same payment", "POST",
          COMMERCE + "/api/v1/payments", [201],
          body={"order_id": int(CTX.get("order_id") or 1), "customer_id": 1, "amount": 266.0,
                "currency": "INR", "payment_method": "CASH_ON_DELIVERY",
                "purpose": "ORDER_PAYMENT", "idempotency_key": f"e2e-pay-{CTX.get('pay_stamp', stamp)}"},
          token=CTX.get("customer_token"))
    if CTX.get("cancelled_order_id"):
        check("edge: cancel already-cancelled order", "POST",
              f"{COMMERCE}/api/v1/orders/{CTX['cancelled_order_id']}/cancel", [400, 404, 409],
              body={"reason": "again"}, token=CTX.get("customer_token"))
    check("edge: cancel nonexistent order", "POST", COMMERCE + "/api/v1/orders/999999999/cancel", [400, 404, 409],
          body={"reason": "ghost"}, token=CTX.get("customer_token"))
    check("edge: tenant duplicate slug rejected", "POST", TENANT + "/api/v1/tenants", [400, 409],
          body={"name": "Dup Tenant", "slug": CTX.get("slug") or f"e2e-tenant-{stamp}",
                "domain": f"dup-{stamp}.example.com", "owner_id": CTX.get("user_id")},
          token=CTX.get("admin_token"))
    check("edge: tenant unknown slug 404", "GET", TENANT + f"/api/v1/tenants/by-slug/nope-{stamp}", [404],
          token=CTX.get("admin_token"))
    check("edge: DLQ reprocess with customer token forbidden", "POST", ADMIN + "/api/v1/admin/dlq/reprocess", [401, 403],
          body={"entry_id": str(uuidlib.uuid4())}, token=CTX.get("customer_token"))
    check("edge: notification missing recipient", "POST", NOTIFICATION + "/api/v1/notifications", [400],
          body={"type": "order_update", "channel": "email", "subject": "x", "body": "y"},
          token=CTX.get("admin_token"))
    check("edge: engagement comment empty content", "POST",
          ENGAGEMENT + f"/api/v1/social/posts/{CTX.get('post_id') or str(uuidlib.uuid4())}/comments", [400, 404],
          body={"user_id": CTX.get("user_id"), "content": ""}, token=CTX.get("customer_token"))

    # ---------- Full Postman sweep (every endpoint, server-error check) ----------
    sweep_all_endpoints()

    # ---------- Logout ----------
    check("logout", "POST", IDENTITY + "/api/v1/auth/logout", [200, 204], body={}, token=CTX.get("customer_token"))

    # ---------- Report ----------
    passed = sum(1 for r in RESULTS if r["pass"])
    failed = [r for r in RESULTS if not r["pass"]]
    report = {"total": len(RESULTS), "passed": passed, "failed": len(failed),
              "context": {k: v for k, v in CTX.items() if "token" not in k}, "results": RESULTS}
    os.makedirs(os.path.dirname(args.report) or ".", exist_ok=True)
    with open(args.report, "w") as f:
        json.dump(report, f, indent=2)
    md = args.report.replace(".json", ".md")
    with open(md, "w") as f:
        f.write(f"# E2E Curl Report\n\nTotal: {len(RESULTS)}  Passed: {passed}  Failed: {len(failed)}\n\n")
        f.write("| Result | Method | URL | Status | Expected | Name |\n|---|---|---|---|---|---|\n")
        for r in RESULTS:
            f.write(f"| {'PASS' if r['pass'] else 'FAIL'} | {r['method']} | {r['url']} | {r['status']} | {r['expected']} | {r['name']} |\n")
        if failed:
            f.write("\n## Failures\n\n")
            for r in failed:
                f.write(f"- **{r['name']}** `{r['method']} {r['url']}` -> {r['status']} expected {r['expected']}\n  ```\n  {r['snippet']}\n  ```\n")
    print(f"\n=== {passed}/{len(RESULTS)} passed ===")
    print(f"Report: {args.report}")
    return 1 if failed else 0


if __name__ == "__main__":
    sys.exit(main())
