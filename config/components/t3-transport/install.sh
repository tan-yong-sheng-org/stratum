#!/usr/bin/env bash
# install.sh - install the t3-transport Host-preserving reverse proxy.
#
# Why this exists: T3 Code derives its OAuth issuer from the request's Host
# header (verified against the shipped binary). A sandbox that publishes a
# port by forwarding to loopback rewrites Host to 127.0.0.1:<port>, so the
# issuer becomes https://127.0.0.1:<port> and the client's callback URL
# never matches. Tailscale Serve avoids this but needs the target
# authenticated to Tailscale, which a fresh sandbox is not.
#
# This proxy listens on listen_port, forwards to the loopback backend, and
# restores Host from X-Forwarded-Host, which the edge proxy already sends.
# It also requests identity encoding because the publisher does not forward
# Content-Encoding.
#
# Idempotent: re-running rewrites the same files and restarts the service.
set -euo pipefail

VERSION="${1:-}"
LISTEN_PORT="${STRATUM_COMPONENT_LISTEN_PORT:-3774}"
BACKEND_PORT="${STRATUM_COMPONENT_BACKEND_PORT:-3773}"
LOG_FILE="${STRATUM_COMPONENT_LOG_FILE:-/tmp/t3-transport.log}"

PROXY_DIR="$HOME/.local/share/stratum/t3-transport"
mkdir -p "$PROXY_DIR"

# The proxy source. Stdlib-only Python: a sandbox may not have pip, and a
# compiled dependency would be a second thing to update.
cat > "$PROXY_DIR/hostproxy.py" <<'PYEOF'
#!/usr/bin/env python3
"""Host-preserving reverse proxy for reaching a loopback-bound T3 server.

The edge proxy a sandbox uses to publish a port rewrites Host to
127.0.0.1:<port> but forwards the original hostname in X-Forwarded-Host.
T3 derives its OAuth issuer from Host, so restore it.

Args: listen_port backend_host:backend_port log_file
"""
import http.client
import http.server
import sys

LISTEN_PORT = int(sys.argv[1])
BACKEND_HOST, BACKEND_PORT = sys.argv[2].rsplit(":", 1)
BACKEND_PORT = int(BACKEND_PORT)
LOG_FILE = sys.argv[3]
HOP_BY_HOP = {"connection", "keep-alive", "proxy-authenticate",
              "proxy-authorization", "te", "trailers",
              "transfer-encoding", "upgrade"}


class Proxy(http.server.BaseHTTPRequestHandler):
    protocol_version = "HTTP/1.1"

    def log_message(self, fmt, *args):
        try:
            with open(LOG_FILE, "a") as fh:
                fh.write("%s - %s\n" % (self.address_string(), fmt % args))
        except OSError:
            pass

    def _forward(self, method):
        length = int(self.headers.get("Content-Length") or 0)
        body = self.rfile.read(length) if length else None
        headers = {}
        for name, value in self.headers.items():
            low = name.lower()
            if low in HOP_BY_HOP or low == "host":
                continue
            headers[name] = value
        # Restore the original Host: the publisher rewrites it to the
        # loopback target, and T3 derives its OAuth issuer from it.
        fwd_host = self.headers.get("X-Forwarded-Host")
        if fwd_host:
            headers["Host"] = fwd_host
        # The publisher does not forward Content-Encoding, so ask for identity.
        headers["Accept-Encoding"] = "identity"
        if self.headers.get("X-Forwarded-Proto"):
            headers["X-Forwarded-Proto"] = self.headers["X-Forwarded-Proto"]

        try:
            conn = http.client.HTTPConnection(BACKEND_HOST, BACKEND_PORT, timeout=300)
            conn.request(method, self.path, body=body, headers=headers)
            resp = conn.getresponse()
            payload = resp.read()
            self.send_response(resp.status)
            for name, value in resp.getheaders():
                if name.lower() in HOP_BY_HOP or name.lower() == "transfer-encoding":
                    continue
                self.send_header(name, value)
            self.send_header("Content-Length", str(len(payload)))
            self.end_headers()
            self.wfile.write(payload)
            conn.close()
        except OSError as exc:
            self.send_error(502, "backend unavailable: %s" % exc)

    do_GET = lambda self: self._forward("GET")
    do_POST = lambda self: self._forward("POST")
    do_PUT = lambda self: self._forward("PUT")
    do_PATCH = lambda self: self._forward("PATCH")
    do_DELETE = lambda self: self._forward("DELETE")
    do_OPTIONS = lambda self: self._forward("OPTIONS")


class Server(http.server.ThreadingHTTPServer):
    daemon_threads = True
    allow_reuse_address = True


if __name__ == "__main__":
    Server(("0.0.0.0", LISTEN_PORT), Proxy).serve_forever()
PYEOF

chmod +x "$PROXY_DIR/hostproxy.py"
: > "$LOG_FILE" 2>/dev/null || true

UNIT_DIR="$HOME/.config/systemd/user"
mkdir -p "$UNIT_DIR"
cat > "$UNIT_DIR/t3-transport.service" <<EOF
[Unit]
Description=T3 transport: Host-preserving proxy to the loopback T3 server
After=default.target

[Service]
ExecStart=/usr/bin/env python3 $PROXY_DIR/hostproxy.py $LISTEN_PORT 127.0.0.1:$BACKEND_PORT $LOG_FILE
Restart=always
RestartSec=3

[Install]
WantedBy=default.target
EOF

if command -v systemctl >/dev/null 2>&1 && systemctl --user show-environment >/dev/null 2>&1; then
  systemctl --user daemon-reload
  systemctl --user enable --now t3-transport.service >/dev/null 2>&1 || true
  systemctl --user restart t3-transport.service >/dev/null 2>&1 || true
else
  # No usable systemd user session (some sandboxes). Run it as a plain
  # background process so the transport still works.
  pkill -f "hostproxy.py $LISTEN_PORT" 2>/dev/null || true
  nohup python3 "$PROXY_DIR/hostproxy.py" "$LISTEN_PORT" "127.0.0.1:$BACKEND_PORT" "$LOG_FILE" \
    >/dev/null 2>&1 &
fi

# Wait for the listener to come up.
for _ in $(seq 1 20); do
  if (exec 3<>"/dev/tcp/127.0.0.1/$LISTEN_PORT") 2>/dev/null; then
    exec 3>&- 3<&-
    break
  fi
  sleep 0.25
done

# Report what is actually listening, so a silent failure is visible.
ss -ltn 2>/dev/null | grep ":$LISTEN_PORT " || netstat -ltn 2>/dev/null | grep ":$LISTEN_PORT " || true

printf '[ok] t3-transport installed: 127.0.0.1:%s -> 127.0.0.1:%s\n' "$LISTEN_PORT" "$BACKEND_PORT"
