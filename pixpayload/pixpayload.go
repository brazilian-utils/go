// Package pixpayload generates, parses and validates a Pix BR Code
// payload (the string behind a Pix QR Code / "Pix copia e cola").
package pixpayload

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/brazilian-utils/go/helpers"
	"github.com/brazilian-utils/go/pixkey"
	"github.com/brazilian-utils/go/text"
)

const (
	pixGUI = "br.gov.bcb.pix"

	// absentTxID is what a payload without a transaction ID carries.
	absentTxID = "***"

	maxURLLength          = 77
	maxMerchantNameLength = 25
	maxMerchantCityLength = 15
	maxDescriptionLength  = 72
	maxAccountInfoLength  = 99
	maxAmountLength       = 13
)

var (
	// urlRegex matches the location of a dynamic Pix: a host with at least
	// one dot and an optional path, without scheme, port or query string.
	urlRegex = regexp.MustCompile(`^[a-zA-Z0-9](?:[a-zA-Z0-9-]*[a-zA-Z0-9])?(?:\.[a-zA-Z0-9](?:[a-zA-Z0-9-]*[a-zA-Z0-9])?)+` +
		`(?:/(?:%[0-9a-fA-F]{2}|[a-zA-Z0-9._~!$&'()*+,;=:@-])*)*$`)
	txIDRegex         = regexp.MustCompile(`^[A-Za-z0-9]{1,25}$`)
	amountRegex       = regexp.MustCompile(`^\d+(?:\.\d{0,2})?$`)
	categoryCodeRegex = regexp.MustCompile(`^\d{4}$`)
	ispbRegex         = regexp.MustCompile(`^\d{8}$`)
)

// Info is the information parsed from a Pix BR Code payload.
type Info struct {
	// Key is the Pix key of a payload without a URL.
	Key string `json:"key,omitempty"`
	// URL is the location of a dynamic Pix, without the scheme.
	URL string `json:"url,omitempty"`
	// Description is the free text for the payer.
	Description string `json:"description,omitempty"`
	// WithdrawalFacilitator is the ISPB of the institution that hands out
	// the cash in a Pix Saque or a Pix Troco.
	WithdrawalFacilitator string `json:"withdrawalFacilitator,omitempty"`
	MerchantName          string `json:"merchantName"`
	MerchantCity          string `json:"merchantCity"`
	// Amount and TxID are left out of a payload with a URL, whose location
	// has the ones that count.
	Amount            *float64 `json:"amount,omitempty"`
	TxID              string   `json:"txid,omitempty"`
	PointOfInitiation string   `json:"pointOfInitiation"` // "static" or "dynamic"
}

// IsValid validates a Pix BR Code payload: the TLV structure, the CRC-16, the
// mandatory objects and the content of the Pix ones, including the key, which
// has to be in its canonical form (see pixkey.GetInfo).
func IsValid(value string) bool {
	return GetInfo(value) != nil
}

// GetInfo parses a Pix BR Code payload into its fields; returns nil for
// anything IsValid rejects.
func GetInfo(value string) *Info {
	fields := parsePayload(helpers.TrimSpace(value))
	if fields == nil {
		return nil
	}
	account := findAccountInfo(fields)
	if account == nil {
		return nil
	}

	info := &Info{
		Key:                   account["01"],
		URL:                   account["25"],
		Description:           account["02"],
		WithdrawalFacilitator: account["03"],
		MerchantName:          fields["59"],
		MerchantCity:          fields["60"],
		PointOfInitiation:     "static",
	}
	if info.URL != "" || fields["01"] == "12" {
		info.PointOfInitiation = "dynamic"
	}

	amount, hasAmount := fields["54"]
	txID := parseTLV(fields["62"])["05"]
	if txID == "" || hasAmount && !isValidAmount(amount, account) {
		return nil
	}
	if info.URL != "" {
		return info
	}

	if hasAmount {
		reais, _ := strconv.ParseFloat(amount, 64)
		info.Amount = &reais
	}
	if txID != absentTxID {
		if !txIDRegex.MatchString(txID) {
			return nil
		}
		info.TxID = txID
	}
	return info
}

// parsePayload returns the root objects of a payload, or nil when the CRC, the
// structure or an object that is the same in every Pix is wrong.
func parsePayload(payload string) map[string]string {
	content := len(payload) - len("6304XXXX")
	if content <= 0 || payload[content:content+4] != "6304" {
		return nil
	}
	if !strings.EqualFold(payload[content+4:], checksum(payload[:content+4])) {
		return nil
	}
	// The CRC has to be an object of its own, and not the end of another one.
	fields := parseTLV(payload[:content])
	if fields == nil || !strings.HasPrefix(payload, "000201") {
		return nil
	}
	if _, repeated := fields["63"]; repeated {
		return nil
	}

	pointOfInitiation, hasPointOfInitiation := fields["01"]
	if hasPointOfInitiation && pointOfInitiation != "11" && pointOfInitiation != "12" {
		return nil
	}
	if !categoryCodeRegex.MatchString(fields["52"]) || fields["53"] != "986" || fields["58"] != "BR" ||
		fields["59"] == "" || size(fields["59"]) > maxMerchantNameLength ||
		fields["60"] == "" || size(fields["60"]) > maxMerchantCityLength {
		return nil
	}
	return fields
}

// findAccountInfo returns the objects of the first merchant account information
// (26 to 51) of the Pix, or nil when there is none or it is not valid.
func findAccountInfo(fields map[string]string) map[string]string {
	for id := 26; id <= 51; id++ {
		account := parseTLV(fields[strconv.Itoa(id)])
		if !strings.EqualFold(account["00"], pixGUI) {
			continue
		}

		key, url, facilitator := account["01"], account["25"], account["03"]
		if url != "" {
			if key != "" || facilitator != "" || !urlRegex.MatchString(url) {
				return nil
			}
			return account
		}
		info := pixkey.GetInfo(key)
		if info == nil || info.Value != key || facilitator != "" && !ispbRegex.MatchString(facilitator) {
			return nil
		}
		return account
	}
	return nil
}

// isValidAmount checks an amount object. Only a payload whose amount is defined
// elsewhere (by the URL or by the withdrawal) may carry 0.
func isValidAmount(amount string, account map[string]string) bool {
	if !amountRegex.MatchString(amount) || len(amount) > maxAmountLength {
		return false
	}
	return strings.ContainsAny(amount, "123456789") || account["25"] != "" || account["03"] != ""
}

// GeneratePixPayloadParams carries the fields of a payload to build.
// Exactly one of Key (static) or URL (dynamic) must be given.
type GeneratePixPayloadParams struct {
	// Key is a Pix key; it is written in its canonical form (see
	// pixkey.GetInfo).
	Key string
	// URL is the location of a dynamic Pix, without the scheme, up to 77
	// characters.
	URL string
	// MerchantName and MerchantCity are mandatory. They are written without
	// accents and cut to 25 and 15 characters.
	MerchantName string
	MerchantCity string
	// Amount is in reais, with up to 2 decimal places. Only with Key.
	Amount *float64
	// TxID is the transaction ID, 1 to 25 letters and digits. Only with Key.
	TxID string
	// Description is written without accents and cut to the room the key or
	// the URL leaves for it, up to 72 characters.
	Description string
}

// Generate builds a Pix BR Code payload; returns "" when neither or both
// of Key/URL are given, or any field is invalid.
func Generate(params GeneratePixPayloadParams) string {
	if (params.Key != "") == (params.URL != "") {
		return ""
	}

	account := field("00", pixGUI)
	pointOfInitiation := ""
	if params.URL != "" {
		if len(params.URL) > maxURLLength || !urlRegex.MatchString(params.URL) || params.Amount != nil || params.TxID != "" {
			return ""
		}
		account += field("25", params.URL)
		pointOfInitiation = field("01", "12")
	} else {
		key := pixkey.GetInfo(params.Key)
		if key == nil {
			return ""
		}
		account += field("01", key.Value)
	}
	room := min(maxDescriptionLength, maxAccountInfoLength-len(account)-len(field("02", "")))
	if description := toASCII(params.Description, max(room, 0)); description != "" {
		account += field("02", description)
	}

	merchantName := toASCII(params.MerchantName, maxMerchantNameLength)
	merchantCity := toASCII(params.MerchantCity, maxMerchantCityLength)
	if merchantName == "" || merchantCity == "" {
		return ""
	}

	amount := ""
	if params.Amount != nil {
		formatted := formatAmount(*params.Amount)
		if formatted == "" {
			return ""
		}
		amount = field("54", formatted)
	}

	txID := absentTxID
	if params.TxID != "" {
		if !txIDRegex.MatchString(params.TxID) {
			return ""
		}
		txID = params.TxID
	}

	payload := field("00", "01") +
		pointOfInitiation +
		field("26", account) +
		field("52", "0000") +
		field("53", "986") +
		amount +
		field("58", "BR") +
		field("59", merchantName) +
		field("60", merchantCity) +
		field("62", field("05", txID)) +
		"6304"
	return payload + checksum(payload)
}

// formatAmount writes an amount with 2 decimal places, or returns "" when it is
// not positive, does not fit or has more decimal places. Anything beyond the
// 10th place is noise of a float64 (0.1 + 0.2).
func formatAmount(amount float64) string {
	formatted := strconv.FormatFloat(amount, 'f', 2, 64)
	if !amountRegex.MatchString(formatted) || len(formatted) > maxAmountLength ||
		!strings.ContainsAny(formatted, "123456789") {
		return ""
	}
	rounded, _ := strconv.ParseFloat(formatted, 64)
	exact, _ := strconv.ParseFloat(strconv.FormatFloat(amount, 'f', 10, 64), 64)
	if rounded != exact {
		return ""
	}
	return formatted
}

var spaceRegex = regexp.MustCompile(`[` + helpers.Whitespace + `]+`)

// toASCII removes the accents and any other character that is not printable
// ASCII, joins runs of spaces and cuts the text to max characters.
func toASCII(value string, max int) string {
	value = spaceRegex.ReplaceAllString(text.RemoveAccents(value), " ")
	value = strings.Map(func(r rune) rune {
		if r < ' ' || r > '~' {
			return -1
		}
		return r
	}, value)
	value = helpers.TrimSpace(spaceRegex.ReplaceAllString(value, " "))
	if len(value) > max {
		value = value[:max]
	}
	return helpers.TrimSpace(value)
}

func checksum(payload string) string {
	return fmt.Sprintf("%04X", crc16CCITT(payload))
}
