package generate

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"net/http"
)

// TrustCertificate makes Fetch accept, besides the certificate authorities of
// the system, the PEM certificate of an authority the system does not have
// yet. The connections are still verified.
func TrustCertificate(certificate []byte) error {
	pool, err := x509.SystemCertPool()
	if err != nil {
		return err
	}
	if !pool.AppendCertsFromPEM(certificate) {
		return errors.New("no certificate in the PEM")
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.TLSClientConfig = &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12}
	client.Transport = transport
	return nil
}
