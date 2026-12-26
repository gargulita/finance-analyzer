"""Exercise the actual nginx, API and database with an isolated account."""
from datetime import datetime, timezone
import json
import secrets
import sys
import urllib.error
import urllib.request

base = sys.argv[1] if len(sys.argv) > 1 else "http://127.0.0.1:18081"
token = ""


def api(path, body=None, expected=200):
    req = urllib.request.Request(base + "/api/" + path,
                                 json.dumps(body).encode() if body else None,
                                 {"Content-Type": "application/json", "Authorization": "Bearer " + token})
    try:
        response = urllib.request.urlopen(req, timeout=10)
    except urllib.error.HTTPError as error:
        response = error
    with response:
        payload = json.load(response)
        assert response.status == expected, (path, response.status, payload.get("code"))
        print(response.status, req.get_method(), path, payload.get("code", "OK"))
        return payload


assert b"Finance Analyzer" in urllib.request.urlopen(base, timeout=10).read()
for module in ("app.mjs", "model.mjs"):
    with urllib.request.urlopen(base + "/" + module, timeout=10) as js:
        assert js.headers.get_content_type() in ("application/javascript", "text/javascript")
print("Version:", api("health")["version"])
api("transactions", expected=401)
auth = dict(email=secrets.token_hex(8) + "@example.test", password=secrets.token_urlsafe(16))
api("users", auth, 201)
token = api("auth/login", auth)["access_token"]
now = datetime.now(timezone.utc).isoformat()
tx = dict(type="expense", category="Coffee", currency="RUB", amount_cents=25000, occurred_at=now, note="Smoke")
api("budgets", dict(category="Coffee", currency="RUB", month=now, limit_cents=40000), 201)
api("transactions", tx, 201)
assert api("transactions", tx, 409)["code"] == "BUDGET_EXCEEDED"
assert api("transactions")["total"] == 1
print("PASS: web, authentication, budget limit, persistence")

