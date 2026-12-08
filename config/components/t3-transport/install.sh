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

WebSocket upgrades are tunneled as raw bytes after the handshake, so T3
Code can hold an open /ws connection through the published port.

The access log never stores a query string: T3 WebSocket URLs carry
temporary connection credentials in their parameters.

Args: listen_port backend_host:backend_port log_file
"""
import http.client
import http.server
import re
import socket
import sys
import threading

_QUERY_RE = re.compile(r"\?[^\s\"']*")

LISTEN_PORT = int(sys.argv[1])
BACKEND_HOST, BACKEND_PORT = sys.argv[2].rsplit(":", 1)
BACKEND_PORT = int(BACKEND_PORT)
LOG_FILE = sys.argv[3]
HOP_BY_HOP = {"connection", "keep-alive", "proxy-authenticate",
              "proxy-authorization", "te", "trailers",
              "transfer-encoding", "upgrade"}
def _keepalive(sock):
    """Let the kernel detect peers that die without a FIN.

    The pump threads block in recv(); without keepalive a silently dead
    peer would hold them forever. The probes are answered by the peer's
    TCP stack, so an idle but alive WebSocket is unaffected.
    """
    try:
        sock.setsockopt(socket.SOL_SOCKET, socket.SO_KEEPALIVE, 1)
        for name, value in (("TCP_KEEPIDLE", 60), ("TCP_KEEPINTVL", 10), ("TCP_KEEPCNT", 3)):
            opt = getattr(socket, name, None)
            if opt is not None:
                sock.setsockopt(socket.IPPROTO_TCP, opt, value)
    except OSError:
        pass


def redact_path(path):
    """Return the request target with the query string removed entirely.

    The query string is not logged at all: T3 WebSocket URLs carry
    temporary connection credentials in their parameters, and even a
    bare parameter name reveals which credential is in use. Splitting on
    the first '?' also cannot crash on a malformed request target.
    """
    return path.split("?", 1)[0]


class Proxy(http.server.BaseHTTPRequestHandler):
    protocol_version = "HTTP/1.1"

    def log_request(self, code="-", size="-"):
        # The default handler logs the raw request line, which carries the
        # query string. Redact it before anything is written.
        try:
            request_line = self.requestline.split(" ")
            target = request_line[1] if len(request_line) > 1 else "-"
            with open(LOG_FILE, "a") as fh:
                fh.write("%s - %s %s\n" % (self.address_string(), redact_path(target), code))
        except OSError:
            pass

    def log_message(self, format, *args):
        # send_error() reports through log_error() to here, and the
        # default writes to stderr (journald under systemd) with the raw
        # request line, query string included. Keep it in the access log
        # with the query stripped instead.
        try:
            msg = format % args
        except Exception:
            msg = str(format)
        msg = _QUERY_RE.sub("", msg)
        try:
            with open(LOG_FILE, "a") as fh:
                fh.write("%s - - %s\n" % (self.address_string(), msg))
        except OSError:
            pass

    def _is_upgrade(self):
        upgrade = (self.headers.get("Upgrade") or "").lower()
        connection = (self.headers.get("Connection") or "").lower()
        return upgrade == "websocket" and "upgrade" in connection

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

        if self._is_upgrade():
            self._tunnel(method, headers)
            return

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

    def _tunnel(self, method, headers):
        """Forward a WebSocket handshake, then splice the two sockets.

        The handshake is sent to the backend over a plain socket, built
        from the same prepared headers as ordinary requests so the two
        paths cannot drift. A 101 answer means the upgrade took; the
        response head and any early frames are relayed, then both
        directions are pumped until either side closes. A non-101 answer
        (a 400 from the backend, for instance) is relayed as a normal
        response and the connection ends.
        """
        try:
            backend = socket.create_connection((BACKEND_HOST, BACKEND_PORT), timeout=30)
        except OSError as exc:
            self.send_error(502, "backend unavailable: %s" % exc)
            return
        upgraded = False
        try:
            lines = ["%s %s HTTP/1.1" % (method, self.path)]
            seen = set()
            for name, value in headers.items():
                lines.append("%s: %s" % (name, value))
                seen.add(name.lower())
            # Connection and Upgrade are hop-by-hop, so the prepared
            # headers dropped them; a handshake needs them verbatim.
            for name in ("Connection", "Upgrade"):
                value = self.headers.get(name)
                if value is not None:
                    lines.append("%s: %s" % (name, value))
            # Restore the original Host: the publisher rewrites it to the
            # loopback target, and T3 derives its OAuth issuer from it.
            # Without X-Forwarded-Host fall back to the loopback address,
            # the same default http.client synthesizes for plain requests.
            if "host" not in seen:
                lines.append("Host: %s:%d" % (BACKEND_HOST, BACKEND_PORT))
            backend.sendall(("\r\n".join(lines) + "\r\n\r\n").encode("latin-1"))

            def read_head(pending=b""):
                buf = pending
                while b"\r\n\r\n" not in buf:
                    chunk = backend.recv(65536)
                    if not chunk:
                        return None, b"", 0
                    buf += chunk
                head, _, rest = buf.partition(b"\r\n\r\n")
                status_line = head.split(b"\r\n", 1)[0]
                parts = status_line.split(b" ")
                st = int(parts[1]) if len(parts) > 1 and parts[1].isdigit() else 0
                return head, rest, st

            head, rest, status = read_head()
            # Skip interim responses (100 Continue and friends); only the
            # final head, or the 101 upgrade, is relayed. Bytes already
            # read past an interim head are the next response, not garbage.
            while head is not None and 100 <= status < 200 and status != 101:
                head, rest, status = read_head(rest)
            if head is None:
                self.send_error(502, "backend closed during handshake")
                return
            # send_response() is bypassed on this path, so log by hand.
            try:
                with open(LOG_FILE, "a") as fh:
                    fh.write("%s - %s %s\n" % (self.address_string(), redact_path(self.path), status))
            except OSError:
                pass

            if status != 101:
                # Ordinary HTTP answer: read the whole body, then relay it
                # with a plain Content-Length so chunked and
                # close-delimited replies survive the tunnel intact.
                head_lines = head.split(b"\r\n")
                resp_headers = {}
                for line in head_lines[1:]:
                    if b":" in line:
                        k, _, v = line.partition(b":")
                        resp_headers[k.strip().lower()] = v.strip()

                has_body = method != "HEAD" and not (status < 200 or status in (204, 304))
                buf = [rest]

                def fill(n):
                    while len(buf[0]) < n:
                        chunk = backend.recv(65536)
                        if not chunk:
                            raise OSError("backend closed")
                        buf[0] += chunk

                def read_line():
                    while b"\r\n" not in buf[0]:
                        chunk = backend.recv(65536)
                        if not chunk:
                            raise OSError("backend closed")
                        buf[0] += chunk
                    line, _, buf[0] = buf[0].partition(b"\r\n")
                    return line

                def read_body():
                    if not has_body:
                        return b""
                    cl = resp_headers.get(b"content-length")
                    if cl is not None:
                        try:
                            length = int(cl)
                        except ValueError:
                            length = 0
                        fill(length)
                        body, buf[0] = buf[0][:length], buf[0][length:]
                        return body
                    if b"chunked" in resp_headers.get(b"transfer-encoding", b"").lower():
                        body = bytearray()
                        while True:
                            size_line = read_line().strip()
                            try:
                                size = int(size_line.split(b";", 1)[0], 16)
                            except ValueError:
                                break
                            if size == 0:
                                while read_line() != b"":
                                    pass
                                break
                            fill(size + 2)
                            body += buf[0][:size]
                            buf[0] = buf[0][size + 2:]
                        return bytes(body)
                    # Close-delimited body: no length is known, so the
                    # caller streams it instead of buffering. A response
                    # that runs to gigabytes would otherwise sit in memory.
                    return None

                body = read_body()
                out = [head_lines[0]]
                for line in head_lines[1:]:
                    low = line.split(b":", 1)[0].strip().lower() if b":" in line else b""
                    if low in (b"content-length", b"transfer-encoding", b"connection"):
                        continue
                    out.append(line)
                if body is None:
                    # The head has no length and none can be added without
                    # reading the body, so the response stays
                    # close-delimited: the client reads until the connection
                    # ends. Relay the bytes already buffered and then each
                    # chunk as it arrives. The backend timeout is cleared
                    # because a stream may legitimately pause (an SSE feed),
                    # and after the head is on the wire a 502 would corrupt
                    # it, so a broken socket only ends the stream.
                    out.append(b"Connection: close")
                    self.wfile.write(b"\r\n".join(out) + b"\r\n\r\n")
                    pending, buf[0] = buf[0], b""
                    backend.settimeout(None)
                    while True:
                        try:
                            if pending:
                                self.wfile.write(pending)
                            pending = backend.recv(65536)
                        except OSError:
                            break
                        if not pending:
                            break
                    self.wfile.flush()
                    self.close_connection = True
                    return
                out.append(b"Content-Length: %d" % len(body))
                out.append(b"Connection: close")
                self.wfile.write(b"\r\n".join(out) + b"\r\n\r\n" + body)
                self.wfile.flush()
                self.close_connection = True
                return

            # Upgrade accepted: relay the head plus any early frames, then
            # splice. The handler's rfile may already hold buffered bytes,
            # so drain it into the backend first. peek() does one raw read
            # when the buffer is empty, so bound it with a short timeout.
            self.wfile.write(head + b"\r\n\r\n" + rest)
            self.wfile.flush()
            self.close_connection = True
            upgraded = True
            # Once the 101 head is on the wire an HTTP error response would
            # corrupt the stream, so later failures only close the sockets.
            # Keepalive lets the kernel reap peers that die without FIN.
            _keepalive(self.connection)
            _keepalive(backend)
            backend.settimeout(None)
            try:
                self.connection.settimeout(0.05)
                buffered = self.rfile.peek(65536)
            except (OSError, ValueError):
                buffered = b""
            finally:
                try:
                    self.connection.settimeout(None)
                except OSError:
                    pass
            if buffered:
                backend.sendall(self.rfile.read(len(buffered)))

            def pump(src, dst):
                try:
                    while True:
                        data = src.recv(65536)
                        if not data:
                            break
                        dst.sendall(data)
                except OSError:
                    pass
                finally:
                    try:
                        dst.shutdown(socket.SHUT_WR)
                    except OSError:
                        pass

            to_backend = threading.Thread(target=pump, args=(self.connection, backend), daemon=True)
            to_client = threading.Thread(target=pump, args=(backend, self.connection), daemon=True)
            to_backend.start()
            to_client.start()
            to_backend.join()
            to_client.join()
        except OSError as exc:
            if not upgraded:
                self.send_error(502, "backend unavailable: %s" % exc)
        finally:
            try:
                backend.close()
            except OSError:
                pass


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
