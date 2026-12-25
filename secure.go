package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"math/big"
	"net"
	"time"
)

func secure(conn net.Conn, isHost bool) (net.Conn, string, error) {
	cfg := &tls.Config{MinVersion: tls.VersionTLS13}
	var cert []byte
	var tc *tls.Conn

	if isHost {
		key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if err != nil {
			return nil, "", err
		}
		t := &x509.Certificate{
			SerialNumber: big.NewInt(1),
			NotBefore:    time.Now().Add(-24 * time.Hour),
			NotAfter:     time.Now().Add(24 * time.Hour),
		}
		cert, err = x509.CreateCertificate(rand.Reader, t, t, &key.PublicKey, key)
		if err != nil {
			return nil, "", err
		}
		cfg.Certificates = []tls.Certificate{{Certificate: [][]byte{cert}, PrivateKey: key}}
		tc = tls.Server(conn, cfg)
	} else {
		cfg.InsecureSkipVerify = true
		tc = tls.Client(conn, cfg)
	}

	if err := tc.Handshake(); err != nil {
		return nil, "", err
	}
	if !isHost {
		cert = tc.ConnectionState().PeerCertificates[0].Raw
	}
	sum := sha256.Sum256(cert)
	return tc, fmt.Sprintf("%x", sum[:8]), nil
}
