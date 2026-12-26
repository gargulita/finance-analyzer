"""Transfer only the host platform from Docker to kind's containerd."""
import subprocess as sp


def load(image, node="finance-worker"):
    print("Loading", image, "on", node, flush=True)
    with sp.Popen(["docker", "save", "--platform", "linux/amd64", image], stdout=sp.PIPE) as source:
        sp.run(["docker", "exec", "-i", node, "ctr", "-n", "k8s.io", "images", "import",
                "--platform", "linux/amd64", "-"], stdin=source.stdout, check=True)
        if source.wait():
            raise RuntimeError("docker save failed")


if __name__ == "__main__":
    for image in ["postgres:16-alpine", "prom/prometheus:v3.3.1", "grafana/grafana:11.6.1",
                  "registry.k8s.io/kube-state-metrics/kube-state-metrics:v2.15.0", "prom/node-exporter:v1.9.1"]:
        sp.run(["docker", "pull", image], check=True)
        load(image)
    load("prom/node-exporter:v1.9.1", "finance-control-plane")

