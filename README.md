# mTLS Test Project

A simple Go project demonstrating mutual TLS (mTLS) authentication with support for double-TLS wrapping scenarios.

## Overview

This project contains:
- **Server**: A simple HTTPS server that requires and validates client certificates (mTLS)
- **Client**: A client that supports both direct mTLS and double-TLS scenarios
- **Embedded Certificates**: All certificates are embedded in the binaries for simplicity

## Architecture

### Direct Mode
```
Client ---[mTLS]---> Server
```

### Double-TLS Mode (for proxied environments)
```
Client ---[Outer TLS]---> Proxy/LB ---[Inner mTLS]---> Server
```

The double-TLS mode is useful when your mTLS server is behind a load balancer or reverse proxy that provides its own TLS layer. The client:
1. First establishes a regular TLS connection (validates using system CAs)
2. Then performs mTLS authentication on the inner layer

## Building

### Quick Start
```bash
make all
```

This will:
1. Generate certificates (CA, server cert, client cert)
2. Build both server and client binaries with embedded certificates

### Individual Commands
```bash
make certs   # Generate certificates only
make server  # Build server only
make client  # Build client only
make clean   # Clean up generated files
```

## Running

### Start the Server
```bash
./bin/server
```

The server listens on `:8443` and requires valid client certificates.

### Run the Client (Direct Mode)
```bash
./bin/client
```

This connects directly to `https://localhost:8443` using mTLS.

### Run the Client (Double-TLS Mode)
```bash
./bin/client -url https://backend:8443 -outer loadbalancer.example.com:443
```

This performs actual TLS-in-TLS wrapping:
1. TCP dial to the outer host
2. Wrap with outer TLS layer (validates using system CAs)
3. Wrap with inner mTLS layer (validates using embedded CA + sends client cert)

## Running with Modal (Double-TLS)

The Modal integration runs the mTLS server in a sandbox with `encrypted_ports`, which provides the outer TLS layer. This demonstrates the real-world scenario where your mTLS server sits behind infrastructure that adds its own TLS termination.

### Prerequisites

```bash
pip install modal
modal token new  # if not already authenticated
```

### Running

```bash
# Make sure binaries are built first
make all

# Start the Modal sandbox
python modal_app.py
```

This will:
1. Upload the server binary to Modal via `add_local_file`
2. Create a sandbox with the server running on port 8443
3. Expose it via `encrypted_ports` (Modal provides the outer TLS layer with a public certificate)
4. Print the tunnel URL and client command
5. Stream server logs

Example output:
```
============================================================
mTLS Sandbox Server Started
============================================================
Sandbox ID: sb-xxx
Tunnel URL: https://xxx.modal.run
Outer host: xxx.modal.run:443

To connect with the client:
  ./bin/client -url https://localhost:8443 -outer xxx.modal.run:443

The outer TLS layer is handled by Modal's encrypted_ports.
The inner mTLS layer uses the embedded certificates.
============================================================
```

### Connecting

In another terminal, use the command printed by the Modal script:
```bash
./bin/client -url https://localhost:8443 -outer xxx.modal.run:443
```

You should see:
```
2024/01/01 00:00:00 Using double-TLS mode through: xxx.modal.run:443
2024/01/01 00:00:00 Connecting to: https://localhost:8443
2024/01/01 00:00:00 Dialing outer host: xxx.modal.run:443
2024/01/01 00:00:00 Establishing outer TLS layer (SNI: xxx.modal.run)
2024/01/01 00:00:00 Establishing inner mTLS layer (SNI: localhost)
2024/01/01 00:00:00 Double-TLS connection established
Response (200):
Hello, mtls-client! mTLS connection successful.
2024/01/01 00:00:00 Success!
```

### Connection Flow

```
Client                          Modal                           Sandbox
   |                              |                                |
   |---[TCP connect]------------->|                                |
   |---[Outer TLS handshake]----->| (Modal's public cert)          |
   |   (validated by system CAs)  |                                |
   |                              |---[forwards to sandbox:8443]-->|
   |---[Inner mTLS ClientHello]---|------------------------------>|
   |<--[Inner mTLS ServerHello]---|<------------------------------|
   |   (server cert + cert req)   |                                |
   |---[Client certificate]-------|------------------------------>|
   |<--[HTTP response]------------|<------------------------------|
   |                              |                                |
```

The key insight: Modal's `encrypted_ports` terminates the outer TLS and forwards the decrypted bytes to the sandbox. Those "decrypted" bytes are actually the inner mTLS handshake, which the server in the sandbox then processes.

## Local Testing

Quick test:
```bash
make test
```

This will start the server, run the client, and clean up.

Manual testing:
```bash
# Terminal 1
./bin/server

# Terminal 2
./bin/client
```

You should see:
```
Response (200):
Hello, mtls-client! mTLS connection successful.
```

## Certificate Details

The project uses self-signed certificates for testing:
- **CA**: Root certificate authority
- **Server Certificate**: CN=localhost, signed by CA
- **Client Certificate**: CN=mtls-client, signed by CA

Certificates are embedded in the binaries, so you can distribute them without the `certs/` directory.

## File Structure

```
.
├── Makefile
├── README.md
├── modal_app.py          # Modal sandbox launcher
├── gen-certs.sh          # Certificate generation script
├── server/
│   ├── main.go          # Server implementation
│   └── certs/           # Embedded certificates (copied during build)
├── client/
│   ├── main.go          # Client implementation
│   └── certs/           # Embedded certificates (copied during build)
├── certs/               # Generated certificates (source)
└── bin/                 # Built binaries
    ├── server
    └── client
```

## Notes

- This is a **toy project** for testing/demo purposes
- Certificates are self-signed and embedded in binaries
- Not intended for production use
- The server uses `RequireAndVerifyClientCert` to enforce mTLS
- Minimum TLS version is set to TLS 1.2
