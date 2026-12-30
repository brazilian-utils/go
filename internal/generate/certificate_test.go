package generate

import (
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTrustCertificate(t *testing.T) {
	retryDelay = 0
	defer func() { client.Transport = nil }()
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("ok"))
	}))
	defer server.Close()

	if _, err := Fetch(server.URL); err == nil {
		t.Error("an unknown authority was accepted")
	}
	if err := TrustCertificate([]byte("x")); err == nil {
		t.Error("a file without a certificate was accepted")
	}
	certificate := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw})
	if err := TrustCertificate(certificate); err != nil {
		t.Fatal(err)
	}
	if body, err := Fetch(server.URL); err != nil || string(body) != "ok" {
		t.Errorf("Received: %q, %v", body, err)
	}
}
