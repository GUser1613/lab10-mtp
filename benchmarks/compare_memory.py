import argparse
import json
import os
import subprocess
import sys
import time

import httpx
import psutil


def wait_for_http(url: str, timeout: float = 10.0) -> None:
    deadline = time.time() + timeout
    while time.time() < deadline:
        try:
            r = httpx.get(url, timeout=1.0)
            if r.status_code == 200:
                return
        except Exception:
            pass
        time.sleep(0.2)
    raise RuntimeError(f"Service not ready: {url}")


def measure_rss_mb(proc: psutil.Process, samples: int = 5, delay: float = 0.2) -> float:
    values = []
    for _ in range(samples):
        values.append(proc.memory_info().rss / (1024 * 1024))
        time.sleep(delay)
    return sum(values) / len(values)


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--go", default="src/tasks/M4/go_service")
    parser.add_argument("--py", default="src/tasks/M4/python_service")
    parser.add_argument("--requests", type=int, default=200)
    args = parser.parse_args()

    env = os.environ.copy()

    go_proc = subprocess.Popen(["go", "run", "."], cwd=args.go, stdout=subprocess.PIPE, stderr=subprocess.PIPE)
    py_proc = subprocess.Popen([
        sys.executable,
        "-m",
        "uvicorn",
        "main:app",
        "--port",
        "8000",
    ], cwd=args.py, stdout=subprocess.PIPE, stderr=subprocess.PIPE)

    try:
        wait_for_http("http://localhost:8080/ping")
        wait_for_http("http://localhost:8000/ping")

        for _ in range(args.requests):
            httpx.get("http://localhost:8080/ping", timeout=2.0)
            httpx.get("http://localhost:8000/ping", timeout=2.0)

        go_mem = measure_rss_mb(psutil.Process(go_proc.pid))
        py_mem = measure_rss_mb(psutil.Process(py_proc.pid))

        report = {
            "go_rss_mb": round(go_mem, 2),
            "python_rss_mb": round(py_mem, 2),
        }
        print(json.dumps(report, ensure_ascii=False, indent=2))
        return 0
    finally:
        go_proc.terminate()
        py_proc.terminate()


if __name__ == "__main__":
    raise SystemExit(main())
