package pixpayload_test

import (
	"math"
	"testing"

	"github.com/brazilian-utils/go/pixpayload"
)

const staticExample = "00020126580014br.gov.bcb.pix0136123e4567-e12b-12d1-a456-4266554400005204000053039865802BR5913Fulano de Tal6008BRASILIA62070503***63041D3D"
const withAmountExample = "00020126580014br.gov.bcb.pix0136bee05743-4291-4f3c-9259-595df1307ba1520400005303986540510.005802BR5914Alexandre Lima6010Presidente62160512UmIdQualquer63049404"

// City with more than 15 characters and transaction ID with hyphens.
const outOfSpecExample = "00020126580014br.gov.bcb.pix0136bee05743-4291-4f3c-9259-595df1307ba1520400005303986540510.005802BR5914Alexandre Lima6019Presidente Prudente62180514Um-Id-Qualquer6304D475"
const wrongCRCExample = "00020126580014br.gov.bcb.pix0136123e4567-e12b-12d1-a456-4266554400005204000053039865802BR5913Fulano de Tal6008BRASILIA62070503***63041D3E"

func TestIsValid(t *testing.T) {
	tests := []struct {
		input    string
		expected bool
	}{
		{staticExample, true},
		{withAmountExample, true},
		{wrongCRCExample, false},
		{outOfSpecExample, false},
		{"", false},
		{"00020126580014br.gov.bcb.pix0136123e4567-e12b-12d1-a456-4266554400005204000053039865802BR5913Fulano de Tal6008BRASILIA6304740C", false},                               // without transaction ID
		{"00020126700014br.gov.bcb.pix0136123e4567-e12b-12d1-a456-42665544000003081234567852040000530398654040.005802BR5913Fulano de Tal6008BRASILIA62070503***63043A07", true}, // zero amount with withdrawal facilitator
		{"00020226580014br.gov.bcb.pix0136123e4567-e12b-12d1-a456-4266554400005204000053039865802BR5913Fulano de Tal6008BRASILIA62070503***6304BAA3", false},                    // format indicator 02
		{"00020126580014br.gov.bcb.pix0136123e4567-e12b-12d1-a456-4266554400005204000053038405802BR5913Fulano de Tal6008BRASILIA62070503***63040C88", false},                    // currency other than BRL
		{"00020126580014br.gov.bcb.pix0136123e4567-e12b-12d1-a456-4266554400005204000053039865802AR5913Fulano de Tal6008BRASILIA62070503***6304F417", false},                    // country other than BR
		{"00020126360014br.gov.bcb.pix0114123.456.789-095204000053039865802BR5913Fulano de Tal6008BRASILIA62070503***6304B354", false},                                          // key with mask
		{"00020126400014br.gov.bcb.pix0118Fulano@Example.com5204000053039865802BR5913Fulano de Tal6008BRASILIA62070503***63049F84", false},                                      // key in upper case
		{"00020126580014br.gov.bcb.pix0136123e4567-e12b-12d1-a456-426655440000520400005303986540698.7355802BR5913Fulano de Tal6008BRASILIA62070503***63047FD6", false},          // amount with 3 decimal places
		{"00020126580014br.gov.bcb.pix0136123e4567-e12b-12d1-a456-426655440000520400005303986541499999999999.995802BR5913Fulano de Tal6008BRASILIA62070503***630498EF", false},  // amount too long
		{"00020126330014br.gov.bcb.pix0111123456789095204000053039865802BR5913Fulano de Tal6008BRASILIA62300526AAAAAAAAAAAAAAAAAAAAAAAAAA6304E639", false},                      // transaction ID too long
		{"00020126330014br.gov.bcb.pix0111123456789095204000053039865802BR5913Fulano de Tal6008BRASILIA62130509pedido_426304FF3C", false},                                       // transaction ID with symbol
		{"00020126330014br.gov.bcb.pix0111123456789095204000053039865802BR5926AAAAAAAAAAAAAAAAAAAAAAAAAA6008BRASILIA62070503***63042185", false},                                // merchant name too long
		{"00020126330014br.gov.bcb.pix0111123456789095204000053039865802BR5913Fulano de Tal6019Presidente Prudente62070503***63040E59", false},                                  // merchant city too long
		{"00020126580014br.gov.bcb.pix0136123e4567-e12b-12d1-a456-4266554400005204000053039865802BR5913Fulano de Tal6008BRASILIA62070503***000202630405AB", false},              // repeated format indicator
		{"00020126580014br.gov.bcb.pix0136123e4567-e12b-12d1-a456-4266554400005204000053039865802BR5913Fulano de Tal6008BRASILIA62070503***5903abc63045B77", false},             // repeated ID
		{"00020126580014br.gov.bcb.pix0136123e4567-e12b-12d1-a456-4266554400005204000053039865802BR5913Fulano de Tal6008BRASILIA62070503***6304AAAA63047C97", false},            // repeated CRC
		{"00020126580014br.gov.bcb.pix0136123e4567-e12b-12d1-a456-4266554400005204000053039865802BR5913Fulano de Tãl6008BRASILIA62070503***6304CC2B", true},                     // lengths count characters
		{"  " + staticExample + "\n", true},
	}
	for _, table := range tests {
		if res := pixpayload.IsValid(table.input); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

func TestGetInfo(t *testing.T) {
	info := pixpayload.GetInfo(staticExample)
	if info == nil {
		t.Fatal("Expected non-nil info")
	}
	if info.Key != "123e4567-e12b-12d1-a456-426655440000" || info.MerchantName != "Fulano de Tal" ||
		info.MerchantCity != "BRASILIA" || info.PointOfInitiation != "static" || info.Amount != nil || info.TxID != "" {
		t.Errorf("Unexpected info: %+v", info)
	}

	info2 := pixpayload.GetInfo(withAmountExample)
	if info2 == nil {
		t.Fatal("Expected non-nil info")
	}
	if info2.Key != "bee05743-4291-4f3c-9259-595df1307ba1" || info2.MerchantName != "Alexandre Lima" ||
		info2.MerchantCity != "Presidente" || info2.TxID != "UmIdQualquer" ||
		info2.Amount == nil || *info2.Amount != 10 {
		t.Errorf("Unexpected info: %+v", info2)
	}

	if pixpayload.GetInfo(wrongCRCExample) != nil {
		t.Error("Expected nil for wrong CRC")
	}
	if pixpayload.GetInfo("") != nil {
		t.Error("Expected nil for empty input")
	}
}

func TestGetInfoFields(t *testing.T) {
	info := pixpayload.GetInfo("00020126560014br.gov.bcb.pix0111123456789090219Pagamento do pedido5204000053039865802BR5913Fulano de Tal6008BRASILIA62070503***63041B76")
	if info == nil || info.Key != "12345678909" || info.Description != "Pagamento do pedido" {
		t.Errorf("Unexpected info with description: %+v", info)
	}

	info = pixpayload.GetInfo("00020126700014br.gov.bcb.pix0136123e4567-e12b-12d1-a456-426655440000030812345678520400005303986540550.005802BR5913Fulano de Tal6008BRASILIA62070503***630419A4")
	if info == nil || info.WithdrawalFacilitator != "12345678" || info.Amount == nil || *info.Amount != 50 {
		t.Errorf("Unexpected info with withdrawal: %+v", info)
	}

	// The amount and the transaction ID of a dynamic Pix are not in the payload.
	info = pixpayload.GetInfo("00020101021226480014br.gov.bcb.pix2526pix.example.com/qr/v2/123452040000530398654041.005802BR5901A6001B62100506ABC1236304C7F9")
	if info == nil || info.URL != "pix.example.com/qr/v2/1234" || info.PointOfInitiation != "dynamic" || info.Amount != nil || info.TxID != "" {
		t.Errorf("Unexpected dynamic info: %+v", info)
	}
}

func TestGenerate(t *testing.T) {
	amount := func(value float64) *float64 { return &value }
	const evp = "71c7d9be-4b85-4e43-9f1c-1f3b8b4e9a2d"
	const url = "pix.example.com/qr/v2/1234"
	tests := []struct {
		params   pixpayload.GeneratePixPayloadParams
		expected string
	}{
		{pixpayload.GeneratePixPayloadParams{Key: "123e4567-e12b-12d1-a456-426655440000", MerchantName: "Fulano de Tal", MerchantCity: "BRASILIA"}, "00020126580014br.gov.bcb.pix0136123e4567-e12b-12d1-a456-4266554400005204000053039865802BR5913Fulano de Tal6008BRASILIA62070503***63041D3D"},
		{pixpayload.GeneratePixPayloadParams{Key: "a{b}@example.com", MerchantName: "Fulano", MerchantCity: "Brasilia"}, "00020126380014br.gov.bcb.pix0116a{b}@example.com5204000053039865802BR5906Fulano6008Brasilia62070503***63049AB3"},
		{pixpayload.GeneratePixPayloadParams{Key: "123.456.789-09", MerchantName: "Fulano de Tal", MerchantCity: "Brasília", Amount: amount(123.45)}, "00020126330014br.gov.bcb.pix0111123456789095204000053039865406123.455802BR5913Fulano de Tal6008Brasilia62070503***630479EE"},
		{pixpayload.GeneratePixPayloadParams{URL: "pix.example.com/qr/v2/1234", MerchantName: "Fulano de Tal", MerchantCity: "Brasília"}, "00020101021226480014br.gov.bcb.pix2526pix.example.com/qr/v2/12345204000053039865802BR5913Fulano de Tal6008Brasilia62070503***6304FC66"},
		{pixpayload.GeneratePixPayloadParams{Key: "71c7d9be-4b85-4e43-9f1c-1f3b8b4e9a2d", MerchantName: "João da Silva Sauro Júnior Segundo", MerchantCity: "São José dos Campos do Sul"}, "00020126580014br.gov.bcb.pix013671c7d9be-4b85-4e43-9f1c-1f3b8b4e9a2d5204000053039865802BR5925Joao da Silva Sauro Junio6015Sao Jose dos Ca62070503***63047E1C"},
		{pixpayload.GeneratePixPayloadParams{Key: "71c7d9be-4b85-4e43-9f1c-1f3b8b4e9a2d", MerchantName: "Ação Ñandú", MerchantCity: "Brasília"}, "00020126580014br.gov.bcb.pix013671c7d9be-4b85-4e43-9f1c-1f3b8b4e9a2d5204000053039865802BR5910Acao Nandu6008Brasilia62070503***630495AE"},
		{pixpayload.GeneratePixPayloadParams{Key: "71c7d9be-4b85-4e43-9f1c-1f3b8b4e9a2d", MerchantName: "Fulano", MerchantCity: "Brasília", Amount: amount(10.5), TxID: "PEDIDO42"}, "00020126580014br.gov.bcb.pix013671c7d9be-4b85-4e43-9f1c-1f3b8b4e9a2d520400005303986540510.505802BR5906Fulano6008Brasilia62120508PEDIDO42630418B1"},
		{pixpayload.GeneratePixPayloadParams{Key: "71c7d9be-4b85-4e43-9f1c-1f3b8b4e9a2d", MerchantName: "Fulano", MerchantCity: "Brasília", TxID: "AAAAAAAAAAAAAAAAAAAAAAAAA"}, "00020126580014br.gov.bcb.pix013671c7d9be-4b85-4e43-9f1c-1f3b8b4e9a2d5204000053039865802BR5906Fulano6008Brasilia62290525AAAAAAAAAAAAAAAAAAAAAAAAA6304F4F8"},
		{pixpayload.GeneratePixPayloadParams{Key: "71c7d9be-4b85-4e43-9f1c-1f3b8b4e9a2d", MerchantName: "Fulano", MerchantCity: "Brasília", Description: "Pagamento do pedido"}, "00020126810014br.gov.bcb.pix013671c7d9be-4b85-4e43-9f1c-1f3b8b4e9a2d0219Pagamento do pedido5204000053039865802BR5906Fulano6008Brasilia62070503***6304B302"},
		{pixpayload.GeneratePixPayloadParams{Key: "a&b@example.com", MerchantName: "Fulano", MerchantCity: "Brasilia"}, ""},
		{pixpayload.GeneratePixPayloadParams{Key: evp, MerchantName: "   ", MerchantCity: "Brasilia"}, ""},
		{pixpayload.GeneratePixPayloadParams{Key: evp, MerchantName: "💸", MerchantCity: "Brasilia"}, ""},
		{pixpayload.GeneratePixPayloadParams{Key: evp, MerchantName: "Fulano"}, ""},
		{pixpayload.GeneratePixPayloadParams{Key: evp, MerchantName: "Fulano", MerchantCity: "Brasilia", Amount: amount(0)}, ""},
		{pixpayload.GeneratePixPayloadParams{Key: evp, MerchantName: "Fulano", MerchantCity: "Brasilia", Amount: amount(-5)}, ""},
		{pixpayload.GeneratePixPayloadParams{Key: evp, MerchantName: "Fulano", MerchantCity: "Brasilia", Amount: amount(123.456)}, ""},
		{pixpayload.GeneratePixPayloadParams{Key: evp, MerchantName: "Fulano", MerchantCity: "Brasilia", Amount: amount(99999999999.99)}, ""},
		{pixpayload.GeneratePixPayloadParams{Key: evp, MerchantName: "Fulano", MerchantCity: "Brasilia", TxID: "PED-42"}, ""},
		{pixpayload.GeneratePixPayloadParams{URL: url, MerchantName: "Fulano", MerchantCity: "Brasilia", TxID: "ABC123"}, ""},
		{pixpayload.GeneratePixPayloadParams{URL: url, MerchantName: "Fulano", MerchantCity: "Brasilia", Amount: amount(10)}, ""},
		{pixpayload.GeneratePixPayloadParams{URL: "https://" + url, MerchantName: "Fulano", MerchantCity: "Brasilia"}, ""},
	}
	for _, table := range tests {
		res := pixpayload.Generate(table.params)
		if res != table.expected {
			t.Errorf("Failing for %+v \t Expected: %v | Received: %v", table.params, table.expected, res)
		}
		if res != "" && !pixpayload.IsValid(res) {
			t.Errorf("Generated payload is not valid: %v", res)
		}
	}
}

func TestGenerateAmount(t *testing.T) {
	// 0.1 + 0.2 is 0.30000000000000004
	tenth, fifth := 0.1, 0.2
	for _, amount := range []float64{0.01, 98.73, tenth + fifth, 9999999999.99} {
		info := pixpayload.GetInfo(pixpayload.Generate(pixpayload.GeneratePixPayloadParams{
			Key: "fulano@example.com", MerchantName: "Fulano", MerchantCity: "Brasilia", Amount: &amount,
		}))
		if info == nil || info.Amount == nil || math.Abs(*info.Amount-amount) > 1e-9 {
			t.Errorf("Failing for %v \t Received: %+v", amount, info)
		}
	}
}

func TestGenerateRoundTrip(t *testing.T) {
	payload := pixpayload.Generate(pixpayload.GeneratePixPayloadParams{
		Key:          "123e4567-e12b-12d1-a456-426655440000",
		MerchantName: "Fulano de Tal",
		MerchantCity: "Brasilia",
	})
	if payload == "" {
		t.Fatal("Expected non-empty payload")
	}
	if !pixpayload.IsValid(payload) {
		t.Fatalf("Generated payload is not valid: %v", payload)
	}
	info := pixpayload.GetInfo(payload)
	if info == nil || info.Key != "123e4567-e12b-12d1-a456-426655440000" {
		t.Errorf("Unexpected round-trip info: %+v", info)
	}
}

func TestGenerateValidatesKeyFormat(t *testing.T) {
	validKeys := []string{
		"123.456.789-09",                       // cpf
		"fulano@example.com",                   // email
		"+5561912345678",                       // phone
		"123e4567-e12b-12d1-a456-426655440000", // evp
	}
	for _, key := range validKeys {
		payload := pixpayload.Generate(pixpayload.GeneratePixPayloadParams{
			Key:          key,
			MerchantName: "Fulano de Tal",
			MerchantCity: "Brasilia",
		})
		if payload == "" {
			t.Errorf("Expected non-empty payload for valid key %v", key)
		}
	}

	invalidKeys := []string{"pixkeyalias001", "not-a-key", "12345"}
	for _, key := range invalidKeys {
		payload := pixpayload.Generate(pixpayload.GeneratePixPayloadParams{
			Key:          key,
			MerchantName: "Fulano de Tal",
			MerchantCity: "Brasilia",
		})
		if payload != "" {
			t.Errorf("Expected empty payload for invalid key %v, got %v", key, payload)
		}
	}
}

func TestGenerateRequiresExactlyOneOf(t *testing.T) {
	if res := pixpayload.Generate(pixpayload.GeneratePixPayloadParams{}); res != "" {
		t.Errorf("Expected empty when neither key nor URL is given, got %v", res)
	}
	if res := pixpayload.Generate(pixpayload.GeneratePixPayloadParams{Key: "a", URL: "b"}); res != "" {
		t.Errorf("Expected empty when both key and URL are given, got %v", res)
	}
}
