#!/bin/bash
set -e

# Clean up old certs
rm -rf certs
mkdir -p certs
cd certs

# Generate CA
echo "Generating CA..."
openssl genrsa -out ca-key.pem 4096
openssl req -new -x509 -days 3650 -key ca-key.pem -out ca-cert.pem -subj "/CN=mTLS-CA"

# Generate Server cert with SANs
echo "Generating Server certificate..."
openssl genrsa -out server-key.pem 4096
openssl req -new -key server-key.pem -out server-csr.pem -subj "/CN=localhost"
cat > server-ext.cnf <<EOF
subjectAltName = DNS:localhost,IP:127.0.0.1
EOF
openssl x509 -req -days 3650 -in server-csr.pem -CA ca-cert.pem -CAkey ca-key.pem -CAcreateserial -out server-cert.pem -extfile server-ext.cnf

# Generate Client cert
echo "Generating Client certificate..."
openssl genrsa -out client-key.pem 4096
openssl req -new -key client-key.pem -out client-csr.pem -subj "/CN=mtls-client"
openssl x509 -req -days 3650 -in client-csr.pem -CA ca-cert.pem -CAkey ca-key.pem -CAcreateserial -out client-cert.pem

# Clean up CSRs and config files
rm -f server-csr.pem client-csr.pem server-ext.cnf

echo "Certificates generated successfully!"
ls -la
