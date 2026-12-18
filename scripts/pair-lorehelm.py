#!/usr/bin/env python3
"""Pair an existing Docker Compose LoreHelm API with a migrated LorePier."""

import argparse
import fcntl
import json
import os
from pathlib import Path
import re
import secrets
import subprocess
import tempfile
from urllib.parse import urlsplit
import uuid


KEY = "LOREPIER_PROVISION_API_KEY"
ORIGIN = "LOREPIER_PROVISION_URL"
PUBLIC = "LOREPIER_PUBLIC_URL"
CIPHER = "LOREPIER_ONTOLOGY_CREDENTIAL_KEY"
NAMES = (KEY, ORIGIN, PUBLIC, CIPHER)
TOKEN = re.compile(r"sk-[A-Za-z0-9_-]{43}")
ASSIGNMENT = re.compile(r"^\s*(?:export\s+)?([A-Z][A-Z0-9_]*)\s*=(.*)$")
PROBE = """
const fs = require('node:fs');
const { createSSRFSafeAgents, validateEndpointURL } = require('@lorehelm/api');
const { origin, key } = JSON.parse(fs.readFileSync(0, 'utf8'));
const body = '{}';
const headers = {'Content-Type': 'application/json', 'Content-Length': Buffer.byteLength(body)};
if (key) headers['X-API-Key'] = key;
const url = new URL('/api/v1/system/admin/lorehelm-provision', origin);
(async () => {
  const allow = [url.host];
  try {
    await validateEndpointURL(url.href, 'LorePier provisioning', allow);
  } catch {
    console.log(JSON.stringify({ error: 'endpoint_policy' }));
    return;
  }
  const agents = createSSRFSafeAgents(allow);
  const protocol = url.protocol === 'https:' ? 'https' : 'http';
  try {
    const result = await new Promise((resolve, reject) => {
      const request = require('node:' + protocol).request(url, {
        method: 'POST', headers, agent: agents[protocol + 'Agent'], signal: AbortSignal.timeout(7000),
      }, (response) => {
        const status = response.statusCode;
        if (status !== 400) {
          response.resume();
          resolve({ status });
          return;
        }
        let payload = '';
        response.setEncoding('utf8');
        response.on('data', chunk => {
          payload += chunk;
          if (payload.length > 4096) response.destroy(new Error('oversized response'));
        });
        response.on('error', reject);
        response.on('end', () => {
          try { resolve({ status, code: JSON.parse(payload).code }); }
          catch (error) { reject(error); }
        });
      });
      request.on('error', reject);
      request.end(body);
    });
    console.log(JSON.stringify(result));
  } finally {
    agents.httpAgent.destroy();
    agents.httpsAgent.destroy();
  }
})().catch(error => {
  console.error(error.cause?.code || error.name);
  process.exitCode = 1;
});
"""


def run(command, *, payload=None, timeout=20):
    result = subprocess.run(command, input=payload, text=True, capture_output=True, timeout=timeout)
    if result.returncode:
        raise RuntimeError(f"Deployment command failed: {command[0]} {command[1]} ({result.returncode})")
    return result.stdout


def inspect(container):
    return json.loads(run(["docker", "inspect", "--type", "container", container]))[0]


def config_map(source):
    config = {}
    for line in source.splitlines():
        match = ASSIGNMENT.fullmatch(line)
        if not match or match[1] not in NAMES:
            continue
        if match[1] in config:
            raise RuntimeError(f"Duplicate private setting: {match[1]}")
        config[match[1]] = match[2].split(" #", 1)[0].strip().strip("\"'")
    return config


def set_config(source, updates):
    lines = []
    pending = updates.copy()
    for line in source.splitlines(keepends=True):
        match = ASSIGNMENT.fullmatch(line.rstrip("\r\n"))
        if match and match[1] in updates:
            name = match[1]
            line = f"{name}={pending.pop(name)}\n"
        lines.append(line)
    result = "".join(lines)
    if result and not result.endswith("\n"):
        result += "\n"
    return result + "".join(f"{name}={value}\n" for name, value in pending.items())


def write_private(path, data):
    with tempfile.NamedTemporaryFile("w", dir=path.parent, delete=False) as stream:
        try:
            os.fchmod(stream.fileno(), 0o600)
            stream.write(data)
            stream.flush()
            os.fsync(stream.fileno())
            os.replace(stream.name, path)
        finally:
            Path(stream.name).unlink(missing_ok=True)


def origin(value, *, browser=False):
    parts = urlsplit(value)
    local = parts.hostname in {"localhost", "127.0.0.1", "::1"}
    if (not parts.hostname or parts.username or parts.password or parts.path not in {"", "/"}
            or parts.query or parts.fragment or any(c.isspace() for c in value)
            or (parts.scheme != "https" and not (parts.scheme == "http" and (local or browser)))):
        raise argparse.ArgumentTypeError("provide an origin without credentials or path; use HTTPS for a remote API")
    return f"{parts.scheme}://{parts.netloc}"


def probe(container, upstream, token):
    try:
        result = json.loads(run(["docker", "exec", "-i", container, "node", "-e", PROBE],
                                payload=json.dumps({"origin": upstream, "key": token})))
    except RuntimeError as err:
        raise RuntimeError("Could not reach LorePier with TLS verification from the LoreHelm container") from err
    if result.get("error") == "endpoint_policy":
        raise RuntimeError("LoreHelm's endpoint policy rejected the LorePier origin. Use a permitted host and port.")
    if result == {"status": 400, "code": "invalid_input"} and token:
        return True
    if result.get("status") in {401, 403}:
        return False
    raise RuntimeError(f"LorePier did not return the expected provisioning response (HTTP {result.get('status')})")


def env_map(container):
    return dict(value.split("=", 1) for value in container["Config"]["Env"])


def compose_target(chat):
    labels = chat["Config"]["Labels"]
    group = labels.get("com.docker.compose.project")
    service = labels.get("com.docker.compose.service")
    env_path = Path(labels.get("com.docker.compose.project.environment_file", ""))
    config_paths = labels.get("com.docker.compose.project.config_files", "").split(",")
    if not group or service != "api" or not env_path.is_absolute() or not all(config_paths):
        raise RuntimeError("LoreHelm API must run in Compose with one explicit --env-file")
    if env_path.is_symlink() or not env_path.is_file():
        raise RuntimeError("LoreHelm runtime configuration must be a regular file")
    compose = ["docker", "compose", "--project-name", group,
               "--project-directory", labels["com.docker.compose.project.working_dir"], "--env-file", str(env_path)]
    for name in config_paths:
        compose += ["-f", name]
    return env_path, compose, service


def pair(args, chat, runtime, compose, target):
    original = runtime.read_text()
    config = config_map(original)
    effective = env_map(chat)
    if any(address and origin(address) != args.provision_url for address in (config.get(ORIGIN), effective.get(ORIGIN))):
        raise RuntimeError("LoreHelm already points at a different LorePier instance")
    cipher = config.get(CIPHER) or effective.get(CIPHER) or secrets.token_hex(32)
    if not re.fullmatch(r"[a-fA-F0-9]{64}", cipher):
        raise RuntimeError("LoreHelm has an invalid credential encryption key")
    if effective.get(CIPHER) and cipher != effective[CIPHER]:
        raise RuntimeError("The saved credential encryption key differs from the running LoreHelm configuration")

    token = config.get(KEY) or effective.get(KEY)
    accepted = token and TOKEN.fullmatch(token) and probe(args.chat_container, args.provision_url, token)
    if not accepted:
        # A rejected anonymous probe establishes that the route is reachable
        # before any key is issued. Its empty body can never create a workspace.
        probe(args.chat_container, args.provision_url, None)
        pairing = runtime.with_name(runtime.name + ".lorepier-pairing-id")
        if not pairing.exists():
            write_private(pairing, uuid.uuid4().hex + "\n")
        pairing_id = pairing.read_text().strip()
        if not re.fullmatch(r"[a-f0-9]{32}", pairing_id):
            raise RuntimeError("Invalid saved LoreHelm pairing identity")
        token = run(["docker", "exec", args.rag_container, "/app/LorePier",
                     "lorehelm-provisioning-key", pairing_id], timeout=30).strip()
        if not TOKEN.fullmatch(token) or not probe(args.chat_container, args.provision_url, token):
            raise RuntimeError("The target LorePier did not accept its deployment key")

    updates = {KEY: token, ORIGIN: args.provision_url, PUBLIC: args.public_url, CIPHER: cipher}
    updated = set_config(original, updates)
    if original == updated and all(effective.get(name) == value for name, value in updates.items()):
        print("LoreHelm pairing is already active. Reused the existing key.")
        return
    up = ["up", "-d", "--no-deps", "--pull", "never", "--wait", "--wait-timeout", "100", target]
    activation_started = False
    write_private(runtime, updated)
    try:
        resolved = json.loads(run(compose + ["config", "--format", "json"]))["services"][target]
        if resolved.get("image") != chat["Config"]["Image"] or not all(
            resolved.get("environment", {}).get(name) == value for name, value in updates.items()
        ):
            raise RuntimeError("The Compose API image or resolved pairing settings do not match")
        activation_started = True
        run(compose + up, timeout=135)
        actual = inspect(args.chat_container)
        if (actual["Image"] != chat["Image"] or any(env_map(actual).get(name) != value for name, value in updates.items())
                or not probe(args.chat_container, args.provision_url, token)):
            raise RuntimeError("LoreHelm did not activate the intended pairing")
    except Exception:
        write_private(runtime, original)
        if activation_started:
            run(compose + up, timeout=135)
        raise
    print(f"LoreHelm pairing active ({'reused existing' if accepted else 'initialized managed'} key).")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--chat-container", required=True)
    parser.add_argument("--rag-container", required=True)
    parser.add_argument("--provision-url", type=origin, required=True)
    parser.add_argument("--public-url", type=lambda value: origin(value, browser=True), required=True)
    args = parser.parse_args()
    initial = inspect(args.chat_container)
    runtime, compose, target = compose_target(initial)
    lock_path = runtime.with_name(runtime.name + ".lorepier-pairing.lock")
    with lock_path.open("a") as lock:
        fcntl.flock(lock, fcntl.LOCK_EX)
        pair(args, inspect(args.chat_container), runtime, compose, target)


if __name__ == "__main__":
    os.umask(0o077)
    try:
        main()
    except (RuntimeError, OSError, ValueError, subprocess.TimeoutExpired) as error:
        raise SystemExit(str(error)) from None
