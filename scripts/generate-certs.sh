#!/bin/bash
# Generate self-signed SSL certificates for development
# This script creates certificates for localhost and 127.0.0.1

set -e  # Exit on any error

CERT_DIR="./certs"
mkdir -p "$CERT_DIR"

echo "Generating SSL certificates for development..."

# Generate private key
echo "Creating private key..."
openssl genrsa -out "$CERT_DIR/server.key" 2048

# Generate certificate signing request
echo "Creating certificate signing request..."
openssl req -new -key "$CERT_DIR/server.key" -out "$CERT_DIR/server.csr" \
  -subj "/C=US/ST=Development/L=Local/O=Irrigation Analytics/CN=localhost" \
  -addext "subjectAltName=DNS:localhost,IP:127.0.0.1"

# Generate self-signed certificate (valid for 365 days)
echo "Creating self-signed certificate..."
openssl x509 -req -in "$CERT_DIR/server.csr" -signkey "$CERT_DIR/server.key" \
  -out "$CERT_DIR/server.crt" -days 365 \
  -extfile <(printf "subjectAltName=DNS:localhost,IP:127.0.0.1")

# Set proper permissions
chmod 600 "$CERT_DIR/server.key"
chmod 644 "$CERT_DIR/server.crt"

echo ""
echo "✅ SSL certificates generated successfully!"
echo "Certificate: $CERT_DIR/server.crt"
echo "Private Key: $CERT_DIR/server.key"
echo ""
echo "You can now start the services with HTTPS:"
echo "  make https-up"
echo ""
echo "Test the HTTPS connection:"
echo "  curl -k https://localhost:8443/health"