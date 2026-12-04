"""Publish the canonical build's outputs to the STMPCK development channel."""
import hashlib
from pathlib import Path
import re
import subprocess
import tempfile
import time
from urllib.request import urlopen

from build_android import BUILD_TOOLS

ROOT = Path(__file__).resolve().parent.parent
REPO = "https://github.com/cjtrowbridge/stmpck.git"
RAW = "https://raw.githubusercontent.com/cjtrowbridge/stmpck/main/"
APK = "releases/android/arm64/app/latest.apk"


def git(*args):
    return subprocess.check_output(["git", *args], cwd=ROOT, text=True).strip()


def check_source():
    if git("status", "--porcelain", "--", ".", ":(exclude)releases"):
        raise ValueError("Commit the intended source before publishing, or release from a clean worktree.")


def prepare():
    if git("branch", "--show-current") != "main":
        raise ValueError("Publish from main.")
    if git("remote", "get-url", "--push", "--all", "origin").splitlines() not in (
        [REPO], ["git@github.com:cjtrowbridge/stmpck.git"]
    ):
        raise ValueError("The origin push destination must be cjtrowbridge/stmpck.")
    check_source()
    git("fetch", REPO, "refs/heads/main")
    previous = git("rev-parse", "FETCH_HEAD")
    git("merge-base", "--is-ancestor", previous, "HEAD")
    return previous, git("rev-parse", "HEAD")


def apk_identity(path):
    info = subprocess.check_output([BUILD_TOOLS / "aapt2", "dump", "badging", path], text=True)
    match = re.search(r"^package: name='([^']+)' versionCode='(\d+)'", info, re.MULTILINE)
    if not match:
        raise ValueError("Could not read the packaged Android application ID and version code.")
    return match[1], int(match[2])


def check_upgrade(previous, candidate):
    if candidate[0] != previous[0] or candidate[1] <= previous[1]:
        raise ValueError(f"Published APK {previous}, candidate {candidate}. Keep the package and increase versionCode.")


def sha256(stream):
    digest = hashlib.sha256()
    for block in iter(lambda: stream.read(1024 * 1024), b""):
        digest.update(block)
    return digest.hexdigest()


def verify_download(path, expected):
    # A raw main URL can briefly serve its previous cached contents after a push.
    for attempt in range(25):
        try:
            with urlopen(RAW + path, timeout=30) as response:
                digest = sha256(response)
            if digest == expected:
                print(f"Verified main/{path}  {expected}", flush=True)
                return
            reason = "different bytes"
        except OSError as error:
            reason = str(error)
        if attempt == 24:
            raise ValueError(f"Public verification failed for {path}: {reason}")
        print(f"Waiting for main/{path}: {reason}", flush=True)
        time.sleep(15)


def publish(revisions, outputs):
    previous, source = revisions
    if git("rev-parse", "HEAD") != source:
        raise ValueError("HEAD moved during the build. Rebuild the current revision.")
    check_source()
    paths = [p.relative_to(ROOT).as_posix() for p in outputs]
    if APK not in paths:
        raise ValueError("Publication requires a freshly verified Android APK.")
    with tempfile.TemporaryDirectory() as tmp:
        old = Path(tmp) / "previous.apk"
        with old.open("wb") as stream:
            subprocess.run(["git", "show", f"{previous}:{APK}"], cwd=ROOT, stdout=stream, check=True)
        check_upgrade(apk_identity(old), apk_identity(ROOT / APK))
    hashes = {p: hashlib.sha256((ROOT / p).read_bytes()).hexdigest() for p in paths}
    git("add", "--", *paths)
    if git("diff", "--cached", "--name-only", "--", *paths):
        git("commit", "--only", "-m", "Publish verified STMPCK release artifacts", "--", *paths)
    commit = git("rev-parse", "HEAD")
    git("push", "origin", f"{commit}:refs/heads/main")
    for path, digest in hashes.items():
        verify_download(path, digest)
    if git("ls-remote", REPO, "refs/heads/main").split()[0] != commit:
        raise ValueError("Public main moved during verification. Check the newer release.")
    print(f"Published and verified {commit}", flush=True)
