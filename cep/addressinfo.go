package cep

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/brazilian-utils/go/helpers"
)

// Errors that GetAddressInfo and GetCEPFromAddress wrap, to check with
// errors.Is.
var (
	// ErrValidation is the error of an invalid CEP, address or option.
	ErrValidation = errors.New("cep: invalid argument")
	// ErrNotFound is the error of a CEP or address no service knows.
	ErrNotFound = errors.New("cep: not found")
	// ErrService is the error of a service that did not answer, or answered
	// with an error.
	ErrService = errors.New("cep: service unavailable")
)

// errAmbiguousNotFound is a "not found" that an outage could also have
// produced.
var errAmbiguousNotFound = errors.New("cep: not found or service unavailable")

// lowestCEP is the lowest CEP the Correios assign (01000-000). A smaller
// number is not a CEP that lost its leading zero.
const lowestCEP = "1000000"

// AddressInfo is the address of a CEP, as returned by GetAddressInfo.
type AddressInfo struct {
	// CEP has the 8 digits, without the mask.
	CEP string `json:"cep"`
	// State is the 2-letter state code.
	State string `json:"state"`
	City  string `json:"city"`
	// Neighborhood and Street are empty when the CEP covers a whole city.
	Neighborhood string `json:"neighborhood"`
	Street       string `json:"street"`
}

// GetAddressInfoOptions controls GetAddressInfo.
type GetAddressInfoOptions struct {
	// Providers are the services to ask: "viacep", "brasilapi" and
	// "widenet" (usually unavailable). Unknown names are ignored. Default
	// (nil): "viacep" and "brasilapi".
	Providers []string
	// Timeout limits the whole lookup, retries included. Default (0): no
	// limit.
	Timeout time.Duration
	// Context cancels the lookup, which then fails with the cause of the
	// cancellation. Default (nil): context.Background().
	Context context.Context
}

// provider describes how a CEP service answers.
type provider struct {
	// url has a "%s" where the CEP goes.
	url string
	// The names of the fields of the answer.
	cep, state, city, neighborhood, street string
	// isMiss tells a 200 answer that means the CEP was not found.
	isMiss func(answer map[string]any) bool
	// ambiguous404 is set when the service answers 404 both to an unknown CEP
	// and when the services behind it are down.
	ambiguous404 bool
}

var defaultProviders = []string{"viacep", "brasilapi"}

// providers has the known services. It is a variable so tests can override it.
var providers = map[string]provider{
	"viacep": {
		url: "https://viacep.com.br/ws/%s/json/",
		cep: "cep", state: "uf", city: "localidade", neighborhood: "bairro", street: "logradouro",
		isMiss: func(answer map[string]any) bool { return isSet(answer["erro"]) },
	},
	"brasilapi": {
		url: "https://brasilapi.com.br/api/cep/v1/%s",
		cep: "cep", state: "state", city: "city", neighborhood: "neighborhood", street: "street",
		isMiss:       func(answer map[string]any) bool { return isSet(answer["errors"]) },
		ambiguous404: true,
	},
	"widenet": {
		url: "https://apps.widenet.com.br/busca-cep/api/cep/%s.json",
		cep: "code", state: "state", city: "city", neighborhood: "district", street: "address",
		isMiss: func(answer map[string]any) bool {
			return answer["status"] != float64(http.StatusOK) || answer["ok"] != true
		},
	},
}

// isSet tells whether a flag of an answer is there. ViaCEP sends "erro" as true
// or as "true".
func isSet(value any) bool {
	return value != nil && value != false && value != "" && value != float64(0)
}

// GetAddressInfo looks up the address of a CEP. It asks every provider at the
// same time and returns the first address found, retrying network failures.
//
// cep may be a string, whose other characters are ignored, or a non-negative
// integer, which may have lost the leading zero (1001000 is "01001000").
//
// An address that contradicts the CEP (another CEP, or a state that does not
// own its range) counts as not found. The error wraps ErrValidation,
// ErrNotFound or ErrService.
func GetAddressInfo(cep interface{}, opts ...GetAddressInfoOptions) (*AddressInfo, error) {
	var o GetAddressInfoOptions
	if len(opts) > 0 {
		o = opts[0]
	}

	digits, ok := readLookupCEP(cep)
	if !ok {
		return nil, fmt.Errorf("%w: CEP %v", ErrValidation, cep)
	}
	names := o.Providers
	if names == nil {
		names = defaultProviders
	}
	selected := make([]provider, 0, len(names))
	for _, name := range names {
		if p, known := providers[name]; known {
			selected = append(selected, p)
		}
	}
	if len(selected) == 0 {
		return nil, fmt.Errorf("%w: no known provider", ErrValidation)
	}
	if o.Timeout < 0 {
		return nil, fmt.Errorf("%w: negative timeout", ErrValidation)
	}

	caller := o.Context
	if caller == nil {
		caller = context.Background()
	}
	if caller.Err() != nil {
		return nil, context.Cause(caller)
	}

	// Cancelling on return stops the providers that lost the race.
	ctx, cancel := context.WithCancel(caller)
	defer cancel()
	if o.Timeout > 0 {
		var cancelTimeout context.CancelFunc
		ctx, cancelTimeout = context.WithTimeout(ctx, o.Timeout)
		defer cancelTimeout()
	}

	info, err := race(ctx, selected, digits)
	if err != nil && caller.Err() != nil {
		return nil, context.Cause(caller)
	}
	return info, err
}

// readLookupCEP returns the 8 digits of the CEP to look up.
func readLookupCEP(cep interface{}) (string, bool) {
	written, _ := helpers.LookupString(cep)
	digits := helpers.OnlyNumbers(written)
	if _, isString := cep.(string); !isString && len(digits) == len(lowestCEP) && digits >= lowestCEP {
		digits = "0" + digits
	}
	return digits, IsValid(digits)
}

// race asks the providers and returns the first address found. A "not found"
// wins over a failure of another provider, unless it is ambiguous.
func race(ctx context.Context, selected []provider, cep string) (*AddressInfo, error) {
	type answer struct {
		info *AddressInfo
		err  error
	}
	// The buffer lets the providers that lost the race finish.
	answers := make(chan answer, len(selected))
	for _, p := range selected {
		go func() {
			info, err := p.lookup(ctx, cep)
			answers <- answer{info, err}
		}()
	}

	notFound := false
	var failure error
	for range selected {
		a := <-answers
		switch {
		case a.err == nil:
			return a.info, nil
		case errors.Is(a.err, ErrNotFound):
			notFound = true
		case !errors.Is(a.err, errAmbiguousNotFound):
			failure = a.err
		}
	}
	if notFound || failure == nil {
		return nil, fmt.Errorf("%w: CEP %s", ErrNotFound, cep)
	}
	return nil, fmt.Errorf("%w: %w", ErrService, failure)
}

// lookup asks one provider.
func (p provider) lookup(ctx context.Context, cep string) (*AddressInfo, error) {
	response, err := getWithRetry(ctx, fmt.Sprintf(p.url, cep))
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()

	if p.ambiguous404 && response.StatusCode == http.StatusNotFound {
		return nil, errAmbiguousNotFound
	}
	if response.StatusCode < 200 || response.StatusCode > 299 {
		return nil, fmt.Errorf("unexpected status %s", response.Status)
	}
	var body any
	if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
		return nil, err
	}

	// Anything but an object has no fields.
	answer, _ := body.(map[string]any)
	field := func(name string) string {
		value, _ := answer[name].(string)
		return value
	}
	if p.isMiss(answer) || field(p.cep) == "" {
		return nil, ErrNotFound
	}
	info := &AddressInfo{
		CEP:          helpers.PadLeft(helpers.OnlyNumbers(field(p.cep)), cepSize),
		State:        field(p.state),
		City:         field(p.city),
		Neighborhood: field(p.neighborhood),
		Street:       field(p.street),
	}
	owner := GetState(cep)
	if info.CEP != cep || owner != nil && info.State != "" && strings.ToUpper(info.State) != owner.Code {
		return nil, ErrNotFound
	}
	return info, nil
}
