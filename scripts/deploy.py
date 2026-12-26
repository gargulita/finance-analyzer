"""Build and roll out a revision to the dedicated Terraform cluster."""
import json
from images import load
import os
from pathlib import Path
import secrets
import subprocess as sp
import sys
import time
from urllib.request import urlopen


def run(*args, data=None, capture=False):
    return sp.run(args, input=data, text=True, encoding="utf-8", check=True,
                  stdout=sp.PIPE if capture else None).stdout


def kubectl(*args, **kwargs):
    return run("kubectl", "--kubeconfig", "infra/.kubeconfig", "--context", "kind-finance",
               "-n", "finance", *args, **kwargs)


def apply(text):
    kubectl("apply", "-f", "-", data=text)


def secret(name, values):
    if not kubectl("get", "secret", name, "--ignore-not-found", "-o", "name", capture=True):
        apply(json.dumps(dict(apiVersion="v1", kind="Secret", metadata=dict(name=name), stringData=values)))


def monitoring():
    secret("grafana-admin", {"password": secrets.token_hex(24)})
    for service in ["prometheus", "grafana"]:
        apply(kubectl("create", "configmap", service + "-config", "--from-file=monitoring/" + service,
                      "--dry-run=client", "-o", "yaml", capture=True))
    kubectl("apply", "-f", "k8s/monitoring.yaml")
    for service in ["prometheus", "grafana"]:
        kubectl("rollout", "restart", "deployment/" + service)
        kubectl("rollout", "status", "deployment/" + service, "--timeout=240s")


def release(tag):
    print("Release", tag, flush=True)
    images = []
    for component, path in [("backend", "."), ("web", "web")]:
        image = f"finance-{component}:{tag}"
        run("docker", "build", "--provenance=false", "-t", image, path)
        images.append(image)
    for image in images:
        load(image)
    password = secrets.token_hex(20)
    secret("finance-db", {"password": password})
    if not kubectl("get", "secret", "finance-env", "--ignore-not-found", "-o", "name", capture=True):
        import base64
        password = base64.b64decode(kubectl("get", "secret", "finance-db",
                                          "-o", "jsonpath={.data.password}", capture=True)).decode()
        secret("finance-env", {"DB_DSN": f"postgres://finance:{password}@db:5432/finance?sslmode=disable",
                               "JWT_SECRET": secrets.token_hex(32), "WORKER_INTERVAL": "30s"})
    kubectl("apply", "-f", "k8s/db.yaml")
    kubectl("rollout", "status", "statefulset/db", "--timeout=240s")
    apply(Path("k8s/migrate.yaml").read_text().replace("VERSION_TAG", tag))
    kubectl("wait", "--for=condition=complete", "job/migrate-" + tag, "--timeout=120s")
    apply(Path("k8s/app.yaml").read_text().replace("VERSION_TAG", tag))
    for component in ["api", "worker", "web"]:
        kubectl("rollout", "status", "deployment/" + component, "--timeout=180s")
    for attempt in range(30):
        try:
            with urlopen("http://127.0.0.1:18081/api/health", timeout=4) as response:
                health = json.load(response)
            if health["version"] == tag and health["status"] == "ok":
                print("Verified through web -> API:", health)
                return
        except OSError:
            pass
        time.sleep(2)
    raise RuntimeError("Incorrect version or unavailable API")


if __name__ == "__main__":
    os.chdir(Path(__file__).resolve().parents[1])
    apply("apiVersion: v1\nkind: Namespace\nmetadata: {name: finance}")
    if "--monitoring" in sys.argv:
        monitoring()
    else:
        release(run("git", "rev-parse", "--short=12", "HEAD", capture=True).strip())

