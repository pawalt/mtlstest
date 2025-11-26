package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	_ "embed"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
)

//go:embed certs/client-cert.pem
var clientCert []byte

//go:embed certs/client-key.pem
var clientKey []byte

//go:embed certs/ca-cert.pem
var caCert []byte

func main() {
	serverURL := flag.String("url", "https://localhost:8443", "Server URL")
	outerHost := flag.String("outer", "", "Outer TLS host:port (enables double-TLS mode)")
	flag.Parse()

	// Load client certificate for mTLS
	cert, err := tls.X509KeyPair(clientCert, clientKey)
	if err != nil {
		log.Fatalf("Failed to load client certificate: %v", err)
	}

	// Load CA certificate for server verification (inner mTLS layer)
	caCertPool := x509.NewCertPool()
	if !caCertPool.AppendCertsFromPEM(caCert) {
		log.Fatal("Failed to parse CA certificate")
	}

	// Configure TLS for inner mTLS layer
	mtlsConfig := &tls.Config{
		Certificates: []tls.Certificate{cert},
		RootCAs:      caCertPool,
		MinVersion:   tls.VersionTLS12,
	}

	var client *http.Client

	if *outerHost != "" {
		// Double-TLS mode: outer TLS (regular) + inner mTLS
		log.Printf("Using double-TLS mode through: %s", *outerHost)

		parsedURL, err := url.Parse(*serverURL)
		if err != nil {
			log.Fatalf("Failed to parse server URL: %v", err)
		}

		// Set ServerName for inner mTLS based on the target URL
		mtlsConfig.ServerName = parsedURL.Hostname()

		// Parse outer host to get hostname for SNI
		outerHostname := *outerHost
		if host, _, err := net.SplitHostPort(*outerHost); err == nil {
			outerHostname = host
		}

		transport := &http.Transport{
			DialTLSContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
				// Step 1: Dial TCP to the outer host
				log.Printf("Dialing outer host: %s", *outerHost)
				tcpConn, err := net.Dial("tcp", *outerHost)
				if err != nil {
					return nil, fmt.Errorf("failed to dial outer host: %w", err)
				}

				// Step 2: Wrap with outer TLS (regular cert validation via system CAs)
				outerTLSConfig := &tls.Config{
					ServerName: outerHostname,
					MinVersion: tls.VersionTLS12,
					// Uses system CA pool by default
				}
				log.Printf("Establishing outer TLS layer (SNI: %s)", outerHostname)
				outerTLSConn := tls.Client(tcpConn, outerTLSConfig)
				if err := outerTLSConn.HandshakeContext(ctx); err != nil {
					tcpConn.Close()
					return nil, fmt.Errorf("outer TLS handshake failed: %w", err)
				}

				// Step 3: Wrap with inner TLS (mTLS with embedded certs)
				log.Printf("Establishing inner mTLS layer (SNI: %s)", mtlsConfig.ServerName)
				innerTLSConn := tls.Client(outerTLSConn, mtlsConfig)
				if err := innerTLSConn.HandshakeContext(ctx); err != nil {
					outerTLSConn.Close()
					return nil, fmt.Errorf("inner mTLS handshake failed: %w", err)
				}

				log.Println("Double-TLS connection established")
				return innerTLSConn, nil
			},
		}

		client = &http.Client{
			Transport: transport,
		}
	} else {
		// Direct mTLS mode (single TLS layer)
		log.Println("Using direct mTLS mode")

		transport := &http.Transport{
			TLSClientConfig: mtlsConfig,
		}

		client = &http.Client{
			Transport: transport,
		}
	}

	// Make request
	log.Printf("Connecting to: %s", *serverURL)
	resp, err := client.Get(*serverURL)
	if err != nil {
		log.Fatalf("Request failed: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatalf("Failed to read response: %v", err)
	}

	fmt.Printf("Response (%d):\n%s", resp.StatusCode, string(body))
	log.Println("Success!")
}
