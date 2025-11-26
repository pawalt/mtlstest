import modal
import time
from urllib.parse import urlparse

MTLS_PORT = 8443
TIMEOUT = 300  # 5 minutes

app = modal.App.lookup("mtls-sandbox", create_if_missing=True)

# Build image with the server binary
image = (
    modal.Image.debian_slim()
    .add_local_file("bin/server", "/app/server", copy=True)
)

# Create the sandbox with encrypted_ports for outer TLS
with modal.enable_output():
    sandbox = modal.Sandbox.create(
        "/app/server",
        encrypted_ports=[MTLS_PORT],
        timeout=TIMEOUT,
        image=image,
        app=app,
    )

# Wait for server to start
time.sleep(2)

# Get the tunnel URL (this provides the outer TLS layer)
tunnel = sandbox.tunnels()[MTLS_PORT]

# Parse tunnel URL to get host:port for the client
parsed = urlparse(tunnel.url)
outer_host = parsed.hostname
outer_port = parsed.port or (443 if parsed.scheme == "https" else 80)
outer_host_port = f"{outer_host}:{outer_port}"

print("="*60)
print("mTLS Sandbox Server Started")
print("="*60)
print(f"Sandbox ID: {sandbox.object_id}")
print(f"Tunnel URL: {tunnel.url}")
print(f"Outer host: {outer_host_port}")
print("")
print("To connect with the client:")
print(f"  ./bin/client -url https://localhost:{MTLS_PORT} -outer {outer_host_port}")
print("")
print("The outer TLS layer is handled by Modal's encrypted_ports.")
print("The inner mTLS layer uses the embedded certificates.")
print("="*60)
print("")
print("Waiting for sandbox to finish (or Ctrl+C to exit)...")
print("Sandbox logs:")
print("-"*60)

# Stream sandbox output
for message in sandbox.stdout:
    print(message, end="")

sandbox.wait()
