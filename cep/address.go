package cep

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/brazilian-utils/go/helpers"
	"github.com/brazilian-utils/go/text"
)

// Address represents the address data returned by the ViaCEP API.
type Address struct {
	CEP         string `json:"cep"`
	Logradouro  string `json:"logradouro"`
	Complemento string `json:"complemento"`
	// Unidade is the establishment the CEP belongs to; empty for a street.
	Unidade    string `json:"unidade"`
	Bairro     string `json:"bairro"`
	Localidade string `json:"localidade"`
	UF         string `json:"uf"`
	Estado     string `json:"estado"`
	Regiao     string `json:"regiao"`
	IBGE       string `json:"ibge"`
	GIA        string `json:"gia"`
	DDD        string `json:"ddd"`
	SIAFI      string `json:"siafi"`
}

// viaCEPError is the response shape when a CEP is not found.
// ViaCEP sends "erro" as the boolean true, but in practice has also been
// observed sending it as the string "true" — decoding straight into a bool
// silently fails the Unmarshal in that case, so this accepts either shape.
type viaCEPError struct {
	Erro flexBool `json:"erro"`
}

// flexBool unmarshals from a JSON bool or from a JSON string ("true"/"false").
type flexBool bool

func (b *flexBool) UnmarshalJSON(data []byte) error {
	var asBool bool
	if err := json.Unmarshal(data, &asBool); err == nil {
		*b = flexBool(asBool)
		return nil
	}

	var asString string
	if err := json.Unmarshal(data, &asString); err != nil {
		return err
	}
	*b = flexBool(asString == "true")
	return nil
}

// baseAPIURL is the ViaCEP API base URL. It is a variable so tests can override it.
var baseAPIURL = "https://viacep.com.br/ws"

// validUFs contains all valid Brazilian state abbreviations.
var validUFs = []string{
	"AC", "AL", "AP", "AM", "BA", "CE", "DF", "ES", "GO",
	"MA", "MT", "MS", "MG", "PA", "PB", "PR", "PE", "PI",
	"RJ", "RN", "RS", "RO", "RR", "SC", "SP", "SE", "TO",
}

// GetAddressFromCEP fetches address information for a given CEP using the ViaCEP API.
// cep may be a string, whose other characters are ignored, or a non-negative
// integer, which may have lost the leading zero ("01001000" is 1001000).
// Returns an error if the CEP is invalid or not found.
//
// Prefer GetAddressInfo, which also asks another service and tells the kinds
// of error apart.
func GetAddressFromCEP(cep interface{}) (*Address, error) {
	cleaned, ok := readLookupCEP(cep)
	if !ok {
		return nil, fmt.Errorf("invalid CEP: %v", cep)
	}

	reqURL := fmt.Sprintf("%s/%s/json/", baseAPIURL, cleaned)

	resp, err := http.Get(reqURL)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch CEP: %w", err)
	}
	defer resp.Body.Close()

	// Check for API error response ({"erro": true})
	var raw json.RawMessage
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	var errResp viaCEPError
	if json.Unmarshal(raw, &errResp) == nil && bool(errResp.Erro) {
		return nil, fmt.Errorf("CEP not found: %v", cep)
	}

	var addr Address
	if err := json.Unmarshal(raw, &addr); err != nil {
		return nil, fmt.Errorf("failed to parse address: %w", err)
	}

	return &addr, nil
}

// GetCEPFromAddressParams carries the state (federative unit), city and
// street to look up.
type GetCEPFromAddressParams struct {
	// UF is the 2-letter Brazilian state abbreviation (e.g. "SP", "RJ"),
	// case-insensitive.
	UF string
	// City is the city name.
	City string
	// Street is the street name.
	Street string
}

// minAddressPart is the least number of characters ViaCEP accepts in the city
// and in the street.
const minAddressPart = 3

// GetCEPFromAddress looks up the CEPs of a street using the ViaCEP API, which
// returns at most 50 addresses. The city and the street need at least 3
// characters; accents and surrounding whitespace are ignored. Network failures
// are retried. The error of an invalid address wraps ErrValidation, that of an
// address without results ErrNotFound, and that of an HTTP error ErrService.
func GetCEPFromAddress(params GetCEPFromAddressParams) ([]Address, error) {
	federalUnit := strings.ToUpper(helpers.TrimSpace(params.UF))
	if !helpers.Contains(validUFs, federalUnit) {
		return nil, fmt.Errorf("%w: UF %q", ErrValidation, params.UF)
	}
	city := helpers.TrimSpace(text.RemoveAccents(params.City))
	street := helpers.TrimSpace(text.RemoveAccents(params.Street))
	if utf8.RuneCountInString(city) < minAddressPart || utf8.RuneCountInString(street) < minAddressPart {
		return nil, fmt.Errorf("%w: city and street need at least %d characters", ErrValidation, minAddressPart)
	}

	response, err := getWithRetry(context.Background(), fmt.Sprintf("%s/%s/%s/%s/json/",
		baseAPIURL, federalUnit, url.PathEscape(city), url.PathEscape(street)))
	if err != nil {
		return nil, fmt.Errorf("failed to fetch address: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode > 299 {
		return nil, fmt.Errorf("%w: unexpected status %s", ErrService, response.Status)
	}

	var body json.RawMessage
	if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}
	// ViaCEP answers an object instead of a list when it finds nothing.
	var addresses []Address
	if json.Unmarshal(body, &addresses) != nil || len(addresses) == 0 {
		return nil, fmt.Errorf("%w: %s - %s - %s", ErrNotFound, federalUnit, params.City, params.Street)
	}
	return addresses, nil
}
