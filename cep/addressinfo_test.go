package cep

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

const (
	viaCEPFound    = `{"cep":"01310-100","logradouro":"Avenida Paulista","bairro":"Bela Vista","localidade":"São Paulo","uf":"SP"}`
	brasilAPIFound = `{"cep":"01310100","state":"SP","city":"São Paulo","neighborhood":"Bela Vista","street":"Avenida Paulista"}`
	widenetFound   = `{"status":200,"ok":true,"code":"01310-100","state":"SP","city":"São Paulo","district":"Bela Vista","address":"Avenida Paulista"}`
)

// serve makes a provider answer with a handler while the test runs.
func serve(t *testing.T, name string, handler http.HandlerFunc) {
	t.Helper()
	server := httptest.NewServer(handler)
	original, delay := providers[name], retryDelay
	fake := original
	fake.url = server.URL + "/%s"
	providers[name] = fake
	retryDelay = 0
	t.Cleanup(func() {
		server.Close()
		providers[name], retryDelay = original, delay
	})
}

func answer(status int, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}
}

func hang(_ http.ResponseWriter, r *http.Request) {
	select {
	case <-r.Context().Done():
	case <-time.After(5 * time.Second):
	}
}

// dropConnection closes the connection without an answer.
func dropConnection(http.ResponseWriter, *http.Request) {
	panic(http.ErrAbortHandler)
}

func TestGetAddressInfoProviders(t *testing.T) {
	expected := AddressInfo{CEP: "01310100", State: "SP", City: "São Paulo", Neighborhood: "Bela Vista", Street: "Avenida Paulista"}
	for name, body := range map[string]string{"viacep": viaCEPFound, "brasilapi": brasilAPIFound, "widenet": widenetFound} {
		serve(t, name, func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/01310100" {
				t.Errorf("Unexpected path for %s: %s", name, r.URL.Path)
			}
			_, _ = w.Write([]byte(body))
		})
		for _, cep := range []interface{}{"01310100", "CEP 01310-100", 1310100} {
			info, err := GetAddressInfo(cep, GetAddressInfoOptions{Providers: []string{"unknown", name}})
			if err != nil || *info != expected {
				t.Errorf("Failing for %s and %v \t Expected: %+v | Received: %+v, %v", name, cep, expected, info, err)
			}
		}
	}
}

func TestGetAddressInfoErrors(t *testing.T) {
	tests := []struct {
		name              string
		viacep, brasilapi http.HandlerFunc
		expected          error
	}{
		{"one answers", answer(500, ""), answer(200, brasilAPIFound), nil},
		{"the other hangs", hang, answer(200, brasilAPIFound), nil},
		{"not found", answer(200, `{"erro":"true"}`), answer(404, "{}"), ErrNotFound},
		{"reliable not found wins", answer(200, `{"erro":true}`), answer(500, ""), ErrNotFound},
		{"ambiguous not found loses", answer(500, ""), answer(404, "{}"), ErrService},
		{"both fail", dropConnection, answer(200, "<html>"), ErrService},
		{"not an object", answer(200, "[]"), answer(200, "null"), ErrNotFound},
		{"another CEP", answer(200, `{"cep":"01310-200","uf":"SP"}`), answer(404, ""), ErrNotFound},
		{"another state", answer(200, `{"cep":"01310-100","uf":"PR"}`), answer(404, ""), ErrNotFound},
	}
	for _, table := range tests {
		t.Run(table.name, func(t *testing.T) {
			serve(t, "viacep", table.viacep)
			serve(t, "brasilapi", table.brasilapi)
			info, err := GetAddressInfo("01310100")
			if !errors.Is(err, table.expected) || (err == nil) != (info != nil) {
				t.Errorf("Expected: %v | Received: %+v, %v", table.expected, info, err)
			}
		})
	}
}

func TestGetAddressInfoValidation(t *testing.T) {
	tests := []struct {
		cep  interface{}
		opts GetAddressInfoOptions
	}{
		{"", GetAddressInfoOptions{}},
		{"1310100", GetAddressInfoOptions{}},
		{"013101000", GetAddressInfoOptions{}},
		{123, GetAddressInfoOptions{}},
		{999999, GetAddressInfoOptions{}},
		{-1310100, GetAddressInfoOptions{}},
		{13101.5, GetAddressInfoOptions{}},
		{nil, GetAddressInfoOptions{}},
		{"01310100", GetAddressInfoOptions{Providers: []string{}}},
		{"01310100", GetAddressInfoOptions{Providers: []string{"unknown"}}},
		{"01310100", GetAddressInfoOptions{Timeout: -1}},
	}
	for _, table := range tests {
		if info, err := GetAddressInfo(table.cep, table.opts); info != nil || !errors.Is(err, ErrValidation) {
			t.Errorf("Failing for %v %+v \t Received: %+v, %v", table.cep, table.opts, info, err)
		}
	}
}

func TestGetAddressInfoRetriesNetworkFailures(t *testing.T) {
	requests := 0
	serve(t, "viacep", func(w http.ResponseWriter, r *http.Request) {
		if requests++; requests < 3 {
			dropConnection(w, r)
		}
		_, _ = w.Write([]byte(viaCEPFound))
	})
	if _, err := GetAddressInfo("01310100", GetAddressInfoOptions{Providers: []string{"viacep"}}); err != nil {
		t.Errorf("Expected the third request to work, got %v", err)
	}
}

func TestGetAddressInfoStops(t *testing.T) {
	serve(t, "viacep", hang)
	only := []string{"viacep"}

	if _, err := GetAddressInfo("01310100", GetAddressInfoOptions{Providers: only, Timeout: 20 * time.Millisecond}); !errors.Is(err, ErrService) {
		t.Errorf("Expected ErrService on timeout, got %v", err)
	}

	reason := errors.New("given up")
	ctx, cancel := context.WithCancelCause(context.Background())
	time.AfterFunc(20*time.Millisecond, func() { cancel(reason) })
	for range 2 { // while the request runs, and before it
		if _, err := GetAddressInfo("01310100", GetAddressInfoOptions{Providers: only, Context: ctx}); err != reason {
			t.Errorf("Expected the cause of the cancellation, got %v", err)
		}
	}
}

func TestGetCEPFromAddressErrors(t *testing.T) {
	valid := GetCEPFromAddressParams{UF: " sp ", City: " São Paulo ", Street: "Praça da Sé"}
	tests := []struct {
		name     string
		params   GetCEPFromAddressParams
		handler  http.HandlerFunc
		expected error
	}{
		{"found", valid, func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/SP/Sao Paulo/Praca da Se/json/" {
				t.Errorf("Unexpected path: %s", r.URL.Path)
			}
			_, _ = w.Write([]byte(`[{"cep":"01001-000","estado":"São Paulo","regiao":"Sudeste"}]`))
		}, nil},
		{"empty list", valid, answer(200, "[]"), ErrNotFound},
		{"object", valid, answer(200, `{"erro":true}`), ErrNotFound},
		{"HTTP error", valid, answer(502, ""), ErrService},
		{"short city", GetCEPFromAddressParams{UF: "SP", City: " Sé ", Street: "Paulista"}, nil, ErrValidation},
		{"short street", GetCEPFromAddressParams{UF: "SP", City: "São Paulo", Street: "Sé"}, nil, ErrValidation},
		{"unknown UF", GetCEPFromAddressParams{UF: "XX", City: "São Paulo", Street: "Paulista"}, nil, ErrValidation},
	}
	for _, table := range tests {
		t.Run(table.name, func(t *testing.T) {
			server := httptest.NewServer(table.handler)
			defer server.Close()
			original := baseAPIURL
			baseAPIURL = server.URL
			defer func() { baseAPIURL = original }()

			addresses, err := GetCEPFromAddress(table.params)
			if !errors.Is(err, table.expected) || (err == nil) != (len(addresses) == 1) {
				t.Errorf("Expected: %v | Received: %+v, %v", table.expected, addresses, err)
			}
		})
	}
}
