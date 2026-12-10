# verbs/transport.sh - the SSH endpoint of a sandbox, for
# origins/sandscale/origin.sh. Sourced by origin.sh; not executable on
# its own.

# verb_ssh_config NAME - print a ~/.ssh/config Host block for a
# sandbox.
#
# The vendor has no TCP port to ssh to. A sandbox is reached over a
# WebSocket (subprotocol keystone-ssh.v1), and the connection carries
# the SSH session inside it, so ssh cannot talk to it directly: it
# needs a ProxyCommand that speaks the WebSocket and hands the bytes
# to ssh on its standard input and output.
#
# The kit keeps the block it is given in a file and points ssh at it
# with `ssh -F`, so the block has to be a plain ssh_config block. A
# block without a HostName is dropped by the kit
# (internal/apply/clienthash.go), so the block carries one: the host
# the vendor named, which is what the certificate was issued for.
#
# The certificate is short-lived (the vendor caps it at ten minutes),
# so the block names a CertificateFile and the key that goes with it.
# The adapter writes both under the kit's state directory, where the
# client script's own ssh_config lives, and the block points at them.
#
# The ProxyCommand is a python3 script the adapter writes next to the
# key: it opens the WebSocket, does the WebSocket handshake, and
# copies bytes both ways. It is a plain file with no dependency beyond
# python3, which the adapter already requires.
verb_ssh_config() {
  need_py
  local name="${1:?usage: ssh-config <name>}"
  local id
  id="$(sandbox_id "$name")" || exit $?
  api GET "/sandbox/instances/$id/ssh"
  [ "$API_CODE" = "200" ] || api_fail "get the ssh endpoint of sandbox $name"
  local host user known_hosts cert_path connect_path subprotocol
  host="$(json_field "$API_BODY_FILE" host)"
  user="$(json_field "$API_BODY_FILE" user)"
  known_hosts="$(json_field "$API_BODY_FILE" known_hosts)"
  cert_path="$(json_field "$API_BODY_FILE" certificate_path)"
  connect_path="$(json_field "$API_BODY_FILE" connect_path)"
  subprotocol="$(json_field "$API_BODY_FILE" subprotocol)"
  rm -f "$API_BODY_FILE"
  [ -n "$host" ] || fail "sandbox $name has no ssh host"
  [ -n "$user" ] || fail "sandbox $name has no ssh user"
  [ -n "$connect_path" ] || fail "sandbox $name has no ssh connect path"
  [ -n "$subprotocol" ] || subprotocol="keystone-ssh.v1"

  # The key pair and the bridge live under the kit's state directory,
  # so the client script's own ssh_config file can name them and the
  # key material never reaches ~/.ssh/config.
  local dir="${STRATUM_STATE_DIR:-$HOME/.config/stratum}/client-ssh"
  mkdir -p "$dir" || fail "cannot create $dir"
  chmod 700 "$dir" 2>/dev/null || true
  local key="$dir/sandscale-$name.key"
  local pub="$dir/sandscale-$name.key.pub"
  local cert="$dir/sandscale-$name-cert.pub"
  local bridge="$dir/sandscale-$name-ws.py"
  local known="$dir/sandscale-$name-known-hosts"

  if [ ! -f "$key" ]; then
    command -v ssh-keygen >/dev/null 2>&1 || fail "ssh-keygen is required to reach a sandbox over ssh"
    ssh-keygen -q -t ed25519 -N '' -C "stratum-sandscale-$name" -f "$key" \
      || fail "cannot create an ssh key for sandbox $name"
    chmod 600 "$key"
  fi
  [ -n "$known_hosts" ] && printf '%s\n' "$known_hosts" > "$known"
  chmod 600 "$known" 2>/dev/null || true

  # The certificate is signed for this key, for minutes only. It is
  # fetched fresh here rather than cached, because a stale one is
  # refused by the vendor.
  local pubkey cert_out
  pubkey="$(cat "$pub")"
  cert_out="$(python3 -c 'import json,sys; print(json.dumps({"public_key": sys.argv[1]}))' "$pubkey")"
  api POST "/sandbox/instances/$id/ssh/certificate" -H 'Content-Type: application/json' --data "$cert_out"
  [ "$API_CODE" = "200" ] || api_fail "get an ssh certificate for sandbox $name"
  python3 - "$API_BODY_FILE" "$cert" <<'PY' || fail "cannot read the ssh certificate the API sent"
import json, sys
with open(sys.argv[1]) as f: d = json.load(f)
c = d.get("certificate") or ""
if not c:
    sys.exit("the API sent no ssh certificate")
with open(sys.argv[2], "w") as f:
    f.write(c.strip() + "\n")
PY
  rm -f "$API_BODY_FILE"
  chmod 600 "$cert" 2>/dev/null || true

  # The bridge that carries the ssh session over the WebSocket.
  write_ws_bridge "$bridge" "$connect_path" "$subprotocol"
  chmod 700 "$bridge" 2>/dev/null || true

  # The block. HostName is the host the vendor named: the certificate
  # and the host key are for it. The key is pinned in known_hosts, so
  # ssh does not have to be told to trust it blindly.
  cat <<EOF
Host $name
  HostName $host
  User $user
  Port 22
  IdentityFile $key
  CertificateFile $cert
  IdentitiesOnly yes
  UserKnownHostsFile $known
  StrictHostKeyChecking yes
  ProxyCommand python3 $bridge $connect_path $subprotocol
EOF
  exit 0
}

# write_ws_bridge FILE CONNECT_PATH SUBPROTOCOL - write the script
# that carries an ssh session over the vendor's WebSocket.
write_ws_bridge() {
  cat > "$1" <<'PY'
#!/usr/bin/env python3
"""Carry an ssh session over the Sandscale WebSocket.

ssh speaks to its standard input and output. The vendor's sandbox
ssh endpoint is a WebSocket (subprotocol keystone-ssh.v1) that carries
the same bytes, so this script opens the WebSocket, forwards what ssh
writes to it, and writes what comes back to ssh.

The API key comes from the environment: the credential never lands in
a file or on a command line.
"""
import base64
import os
import socket
import ssl
import struct
import sys

API_HOST = os.environ.get("SANDSCALE_API_HOST", "api.sandscale.dev")
CONNECT_PATH = sys.argv[1]
SUBPROTOCOL = sys.argv[2] if len(sys.argv) > 2 else "keystone-ssh.v1"
TOKEN = os.environ.get("SANDSCALE_API_KEY", "")


def fail(msg):
    sys.stderr.write("sandscale ssh: %s\n" % msg)
    sys.exit(1)


def connect():
    if not TOKEN:
        fail("SANDSCALE_API_KEY is not set")
    key = base64.b64encode(os.urandom(16)).decode()
    request = (
        "GET %s HTTP/1.1\r\n"
        "Host: %s\r\n"
        "Upgrade: websocket\r\n"
        "Connection: Upgrade\r\n"
        "Sec-WebSocket-Key: %s\r\n"
        "Sec-WebSocket-Version: 13\r\n"
        "Sec-WebSocket-Protocol: %s\r\n"
        "Authorization: Bearer %s\r\n"
        "\r\n"
    ) % (CONNECT_PATH, API_HOST, key, SUBPROTOCOL, TOKEN)

    raw = socket.create_connection((API_HOST, 443), timeout=30)
    sock = ssl.create_default_context().wrap_socket(raw, server_hostname=API_HOST)
    sock.sendall(request.encode())

    buf = b""
    while b"\r\n\r\n" not in buf:
        chunk = sock.recv(4096)
        if not chunk:
            fail("the server closed the connection during the handshake")
        buf += chunk
    head = buf.split(b"\r\n\r\n", 1)[0].decode(errors="replace")
    if "101" not in head.split("\r\n")[0]:
        fail("the server refused the websocket: %s" % head.split("\r\n")[0])
    return sock


def frame(payload, opcode=0x2):
    """Frame a payload as a masked client binary frame."""
    mask = os.urandom(4)
    n = len(payload)
    if n < 126:
        header = struct.pack("!BB", 0x80 | opcode, 0x80 | n)
    elif n < 65536:
        header = struct.pack("!BBH", 0x80 | opcode, 0x80 | 126, n)
    else:
        header = struct.pack("!BBQ", 0x80 | opcode, 0x80 | 127, n)
    masked = bytes(b ^ mask[i % 4] for i, b in enumerate(payload))
    return header + mask + masked


def unframe(buf):
    """Yield the payloads in a websocket read buffer.

    Returns the payloads and the bytes that are still incomplete.
    """
    out = []
    while True:
        if len(buf) < 2:
            break
        b0, b1 = buf[0], buf[1]
        opcode = b0 & 0x0F
        masked = b1 & 0x80
        length = b1 & 0x7F
        offset = 2
        if length == 126:
            if len(buf) < offset + 2:
                break
            length = struct.unpack("!H", buf[offset:offset + 2])[0]
            offset += 2
        elif length == 127:
            if len(buf) < offset + 8:
                break
            length = struct.unpack("!Q", buf[offset:offset + 8])[0]
            offset += 8
        mask = b""
        if masked:
            if len(buf) < offset + 4:
                break
            mask = buf[offset:offset + 4]
            offset += 4
        if len(buf) < offset + length:
            break
        payload = buf[offset:offset + length]
        if masked:
            payload = bytes(b ^ mask[i % 4] for i, b in enumerate(payload))
        buf = buf[offset + length:]
        out.append((opcode, payload))
    return out, buf


def main():
    sock = connect()
    stdin = os.fdopen(sys.stdin.fileno(), "rb", 0)
    stdout = os.fdopen(sys.stdout.fileno(), "wb", 0)

    # What ssh writes goes to the sandbox; what the sandbox sends goes
    # back to ssh. The two directions are interleaved by select.
    import select

    pending = b""
    # Bytes of a frame the API has not finished sending. They are kept
    # between reads: discarding them would drop the tail of every frame
    # that arrived split across two recv calls, which is how SSH output
    # quietly loses bytes.
    carry = b""
    stdin_open = True
    sock_open = True
    while stdin_open or sock_open:
        rlist = []
        wlist = []
        if stdin_open:
            rlist.append(stdin)
        if sock_open:
            rlist.append(sock)
        if pending:
            wlist.append(sock)
        if not rlist and not wlist:
            break
        try:
            readable, writable, _ = select.select(rlist, wlist, [], 300)
        except OSError:
            break
        if stdin in readable:
            data = os.read(stdin.fileno(), 65536)
            if not data:
                stdin_open = False
                try:
                    sock.shutdown(socket.SHUT_WR)
                except OSError:
                    pass
            else:
                pending += frame(data)
        if pending and sock in writable:
            sent = sock.send(pending)
            pending = pending[sent:]
        if sock in readable:
            chunk = sock.recv(65536)
            if not chunk:
                sock_open = False
                break
            messages, carry = unframe(carry + chunk)
            for opcode, payload in messages:
                if opcode == 0x8:  # close
                    sock_open = False
                elif opcode == 0x9:  # ping
                    sock.sendall(frame(payload, 0xA))
                elif opcode in (0x1, 0x2):
                    stdout.write(payload)
                    stdout.flush()
    return 0


if __name__ == "__main__":
    sys.exit(main())
PY
}
