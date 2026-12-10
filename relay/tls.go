package main

// HTTPS without a proxy. Each MPC makes its own certificate authority the first time (its
// private key never leaves the device) and signs a server certificate for its current names
// and addresses with it. Browsers warn until the CA is installed, and the page still works
// after "visit anyway"; installing it (GET /ca.crt) makes the warning go away. HTTPS and plain
// HTTP share one port; plain HTTP is served too, or redirected to https:// with -force-https.

import (
	"bufio"
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"log"
	"math/big"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

type certAuthority struct {
	cert *x509.Certificate
	key  *ecdsa.PrivateKey
	pem  []byte // the CA certificate, for /ca.crt

	mu    sync.Mutex
	leaf  *tls.Certificate
	names []string // the leaf's DNS names
	ips   []net.IP // and addresses
}

// loadOrCreateCA reads ca.crt and ca.key from dir, or makes them (key mode 0600).
func loadOrCreateCA(dir string) (*certAuthority, error) {
	certPath, keyPath := filepath.Join(dir, "ca.crt"), filepath.Join(dir, "ca.key")
	if ca, err := readPair(certPath, keyPath); err == nil {
		return ca, nil
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	host, _ := os.Hostname()
	tmpl := &x509.Certificate{
		SerialNumber:          serial(),
		Subject:               pkix.Name{CommonName: "MPC Sidekick CA (" + host + ")", Organization: []string{"MPC Sidekick"}},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().AddDate(10, 0, 0),
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
		BasicConstraintsValid: true,
		IsCA:                  true,
		MaxPathLenZero:        true,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		return nil, err
	}
	keyDER, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(keyPath, pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER}), 0o600); err != nil {
		return nil, err
	}
	if err := os.WriteFile(certPath, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o644); err != nil {
		return nil, err
	}
	log.Printf("made this MPC's certificate authority in %s", dir)
	return readPair(certPath, keyPath)
}

func readPair(certPath, keyPath string) (*certAuthority, error) {
	cb, err := os.ReadFile(certPath)
	if err != nil {
		return nil, err
	}
	kb, err := os.ReadFile(keyPath)
	if err != nil {
		return nil, err
	}
	cblk, _ := pem.Decode(cb)
	kblk, _ := pem.Decode(kb)
	if cblk == nil || kblk == nil {
		return nil, errors.New("bad PEM")
	}
	cert, err := x509.ParseCertificate(cblk.Bytes)
	if err != nil {
		return nil, err
	}
	key, err := x509.ParseECPrivateKey(kblk.Bytes)
	if err != nil {
		return nil, err
	}
	return &certAuthority{cert: cert, key: key, pem: cb}, nil
}

func serial() *big.Int {
	n, _ := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 127))
	return n
}

// localNames: this MPC's host names and addresses, as a browser may reach it.
func localNames() ([]string, []net.IP) {
	host, _ := os.Hostname()
	names := []string{"localhost"}
	if host != "" {
		names = append(names, host, host+".local")
	}
	ips := []net.IP{net.IPv4(127, 0, 0, 1), net.IPv6loopback}
	if addrs, err := net.InterfaceAddrs(); err == nil {
		for _, a := range addrs {
			if n, ok := a.(*net.IPNet); ok && !n.IP.IsLoopback() && !n.IP.IsLinkLocalUnicast() {
				ips = append(ips, n.IP)
			}
		}
	}
	return names, ips
}

// certificate serves the leaf, signing a new one when the client reached this MPC by a
// name or address the current one doesn't cover (the address changed since it was made).
func (ca *certAuthority) certificate(hello *tls.ClientHelloInfo) (*tls.Certificate, error) {
	ca.mu.Lock()
	defer ca.mu.Unlock()
	if ca.leaf != nil && ca.covers(hello) {
		return ca.leaf, nil
	}
	names, ips := localNames()
	if sni := strings.ToLower(hello.ServerName); sni != "" && !slices.Contains(names, sni) {
		names = append(names, sni)
	}
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	tmpl := &x509.Certificate{
		SerialNumber: serial(),
		Subject:      pkix.Name{CommonName: names[len(names)-1]},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().AddDate(0, 0, 397), // Apple's limit for user-trusted CAs is 825 days
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		DNSNames:     names,
		IPAddresses:  ips,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, ca.cert, &key.PublicKey, ca.key)
	if err != nil {
		return nil, err
	}
	ca.leaf = &tls.Certificate{Certificate: [][]byte{der, ca.cert.Raw}, PrivateKey: key}
	ca.names, ca.ips = names, ips
	return ca.leaf, nil
}

func (ca *certAuthority) covers(hello *tls.ClientHelloInfo) bool {
	if sni := strings.ToLower(hello.ServerName); sni != "" {
		return slices.Contains(ca.names, sni)
	}
	if hello.Conn == nil {
		return true
	}
	host, _, err := net.SplitHostPort(hello.Conn.LocalAddr().String())
	ip := net.ParseIP(host)
	return err != nil || ip == nil || slices.ContainsFunc(ca.ips, ip.Equal)
}

// handleCA: GET /ca.crt, the CA certificate to install (iOS offers it as a profile).
func (ca *certAuthority) handleCA(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/x-x509-ca-cert")
	w.Header().Set("Content-Disposition", `attachment; filename="mpc-sidekick-ca.crt"`)
	w.Write(ca.pem)
}

// serveHTTPS serves handler over TLS on addr. Plain HTTP on the same port gets the same
// handler, or a redirect to https:// when force is set.
func serveHTTPS(addr string, ca *certAuthority, handler http.Handler, force bool) error {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	return serveHTTPSOn(ln, ca, handler, force)
}

func serveHTTPSOn(ln net.Listener, ca *certAuthority, handler http.Handler, force bool) error {
	tlsLn := &chanListener{addr: ln.Addr(), conns: make(chan net.Conn), done: make(chan struct{})}
	plainLn := &chanListener{addr: ln.Addr(), conns: make(chan net.Conn), done: make(chan struct{})}
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				tlsLn.close()
				plainLn.close()
				return
			}
			go sniff(c, tlsLn, plainLn)
		}
	}()
	plain := handler
	if force {
		plain = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "https://"+r.Host+r.URL.RequestURI(), http.StatusPermanentRedirect)
		})
	}
	go (&http.Server{Handler: plain, ReadHeaderTimeout: 10 * time.Second}).Serve(plainLn)
	srv := &http.Server{
		ErrorLog:          log.New(quietTLS{}, "", log.LstdFlags),
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		TLSConfig:         &tls.Config{GetCertificate: ca.certificate, MinVersion: tls.VersionTLS12},
	}
	return srv.ServeTLS(tlsLn, "", "")
}

// sniff hands a connection to TLS when it starts with a handshake record (0x16), else to
// plain HTTP.
func sniff(c net.Conn, tlsLn, plainLn *chanListener) {
	c.SetReadDeadline(time.Now().Add(10 * time.Second))
	br := bufio.NewReader(c)
	b, err := br.Peek(1)
	c.SetReadDeadline(time.Time{})
	if err != nil {
		c.Close()
		return
	}
	pc := &peekedConn{Conn: c, r: br}
	if b[0] == 0x16 {
		tlsLn.give(pc)
	} else {
		plainLn.give(pc)
	}
}

type peekedConn struct {
	net.Conn
	r *bufio.Reader
}

func (c *peekedConn) Read(p []byte) (int, error) { return c.r.Read(p) }

// chanListener is a net.Listener fed by sniff.
type chanListener struct {
	addr  net.Addr
	conns chan net.Conn
	done  chan struct{}
	once  sync.Once
}

func (l *chanListener) give(c net.Conn) {
	select {
	case l.conns <- c:
	case <-l.done:
		c.Close()
	}
}

func (l *chanListener) Accept() (net.Conn, error) {
	select {
	case c := <-l.conns:
		return c, nil
	case <-l.done:
		return nil, net.ErrClosed
	}
}

func (l *chanListener) close()         { l.once.Do(func() { close(l.done) }) }
func (l *chanListener) Close() error   { l.close(); return nil }
func (l *chanListener) Addr() net.Addr { return l.addr }

// quietTLS drops "TLS handshake error" lines: a browser that doesn't trust this MPC's
// certificate yet retries every second, and each try would log one.
type quietTLS struct{}

func (quietTLS) Write(p []byte) (int, error) {
	if !bytes.Contains(p, []byte("TLS handshake error")) {
		os.Stderr.Write(p)
	}
	return len(p), nil
}
