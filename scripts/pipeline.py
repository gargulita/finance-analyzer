"""Run a release on the developer's cluster after a local push to main."""
from pathlib import Path
import os
import subprocess as sp
import sys
import time

os.chdir(Path(__file__).resolve().parents[1])


def git(*args):
    return sp.check_output(["git", *args], text=True).strip()


def pipeline():
    for command in [["go", "test", "./..."], ["go", "vet", "./..."],
                    ["node", "--test", "web/test.mjs"],
                    ["terraform", "-chdir=infra", "fmt", "-check"],
                    ["terraform", "-chdir=infra", "init"],
                    ["terraform", "-chdir=infra", "validate"],
                    (["terraform", "-chdir=infra", "plan", "-detailed-exitcode"] if "--watch" in sys.argv
                     else ["terraform", "-chdir=infra", "apply", "-auto-approve"]),
                    [sys.executable, "scripts/deploy.py"], [sys.executable, "scripts/smoke.py"]]:
        print(">", *command, flush=True)
        sp.run(command, check=True)


if "--watch" not in sys.argv:
    pipeline()
else:
    previous = git("rev-parse", "origin/main")
    print("Watching local pushes after", previous, flush=True)
    while True:
        time.sleep(4)
        head = git("rev-parse", "HEAD")
        if (head == previous or head != git("rev-parse", "origin/main")
                or git("branch", "--show-current") != "main" or git("status", "--porcelain", "--untracked-files=no")):
            continue
        previous = head
        print("New main revision:", head, flush=True)
        try:
            pipeline()
        except sp.CalledProcessError as error:
            print("Release failed:", error, flush=True)
        if "--once" in sys.argv:
            break
