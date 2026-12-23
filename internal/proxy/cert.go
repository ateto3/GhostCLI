package proxy

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"os"
	"sync"
	"time"
)

type CertManager struct {
	caCert     *tls.Certificate
	x509ca     *x509.Certificate
	certCache  map[string]*tls.Certificate
	cacheMutex sync.RWMutex
}

// NewCertManager initializes a new CertManager with the given CA certificate and key paths.
// If the files don't exist, it generates a new CA.
func NewCertManager(caCertPath, caKeyPath string) (*CertManager, error) {
	cm := &CertManager{
		certCache: make(map[string]*tls.Certificate),
	}

	// Try to load existing CA
	_, errCert := os.Stat(caCertPath)
	_, errKey := os.Stat(caKeyPath)

	if os.IsNotExist(errCert) || os.IsNotExist(errKey) {
		err := cm.GenerateCA(caCertPath, caKeyPath)
		if err != nil {
			return nil, fmt.Errorf("failed to generate CA: %w", err)
		}
	}

	caTLS, err := tls.LoadX509KeyPair(caCertPath, caKeyPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load CA key pair: %w", err)
	}
	cm.caCert = &caTLS

	cm.x509ca, err = x509.ParseCertificate(cm.caCert.Certificate[0])
	if err != nil {
		return nil, fmt.Errorf("failed to parse CA certificate: %w", err)
	}

	return cm, nil
}

// GenerateCA creates a new self-signed root CA and writes it to the specified paths.
func (cm *CertManager) GenerateCA(caCertPath, caKeyPath string) error {
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return err
	}

	serialNumber, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return err
	}

	template := x509.Certificate{
		SerialNumber: serialNumber,
		Subject: pkix.Name{
			Organization: []string{"GhostCLI Proxy CA"},
			CommonName:   "GhostCLI Proxy CA",
		},
		NotBefore:             time.Now(),
		NotAfter:              time.Now().Add(10 * 365 * 24 * time.Hour),
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign | x509.KeyUsageDigitalSignature,
		BasicConstraintsValid: true,
		IsCA:                  true,
	}

	derBytes, err := x509.CreateCertificate(rand.Reader, &template, &template, &priv.PublicKey, priv)
	if err != nil {
		return err
	}

	certOut, err := os.Create(caCertPath)
	if err != nil {
		return err
	}
	defer certOut.Close()
	if err := pem.Encode(certOut, &pem.Block{Type: "CERTIFICATE", Bytes: derBytes}); err != nil {
		return err
	}

	keyOut, err := os.Create(caKeyPath)
	if err != nil {
		return err
	}
	defer keyOut.Close()
	privBytes, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		return err
	}
	if err := pem.Encode(keyOut, &pem.Block{Type: "PRIVATE KEY", Bytes: privBytes}); err != nil {
		return err
	}

	return nil
}

// GetCertificate returns a TLS certificate for the given hostname, generating and caching it if necessary.
func (cm *CertManager) GetCertificate(hostname string) (*tls.Certificate, error) {
	cm.cacheMutex.RLock()
	cert, ok := cm.certCache[hostname]
	cm.cacheMutex.RUnlock()
	if ok {
		return cert, nil
	}

	cm.cacheMutex.Lock()
	defer cm.cacheMutex.Unlock()

	// Check again in case it was generated while waiting for the lock
	cert, ok = cm.certCache[hostname]
	if ok {
		return cert, nil
	}

	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return nil, fmt.Errorf("failed to generate key for %s: %w", hostname, err)
	}

	serialNumber, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return nil, fmt.Errorf("failed to generate serial number for %s: %w", hostname, err)
	}

	template := x509.Certificate{
		SerialNumber: serialNumber,
		Subject: pkix.Name{
			Organization: []string{"GhostCLI Proxy"},
			CommonName:   hostname,
		},
		NotBefore:             time.Now().Add(-1 * time.Hour),
		NotAfter:              time.Now().Add(365 * 24 * time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		DNSNames:              []string{hostname},
	}

	derBytes, err := x509.CreateCertificate(rand.Reader, &template, cm.x509ca, &priv.PublicKey, cm.caCert.PrivateKey)
	if err != nil {
		return nil, fmt.Errorf("failed to create certificate for %s: %w", hostname, err)
	}

	tlsCert := &tls.Certificate{
		Certificate: [][]byte{derBytes},
		PrivateKey:  priv,
	}

	cm.certCache[hostname] = tlsCert
	return tlsCert, nil
}
