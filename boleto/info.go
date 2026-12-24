package boleto

import (
	"strconv"
	"strings"
	"time"
)

// The fator de vencimento counts days from febrabanBaseDate and starts over
// every factorCycle days, so the same factor stands for several dates. A date
// from daysBefore days before the reference date to daysAfter days after it is
// the one meant.
const (
	minFactor   = 1000
	factorCycle = 9000
	daysBefore  = 3000
	daysAfter   = 5500
)

var febrabanBaseDate = time.Date(1997, time.October, 7, 0, 0, 0, 0, time.UTC)

// GetInfoOptions controls GetInfo.
type GetInfoOptions struct {
	// ReferenceDate resolves the fator de vencimento cycle as of this date
	// instead of today. Pass it whenever the answer has to stay stable.
	ReferenceDate time.Time
}

// Info is the information extracted from a boleto.
type Info struct {
	// BankCode is the 3-digit COMPE code; empty for a boleto de
	// arrecadação.
	BankCode string `json:"bankCode"`
	// AmountCents is the amount in cents.
	AmountCents int64 `json:"amount"`
	// DueDate is nil when the boleto carries no fator de vencimento (a
	// factor below 1000) and for a boleto de arrecadação.
	DueDate *time.Time `json:"expirationDate"`
	// ISPB identifies an institution without a COMPE code (bank code 988);
	// empty for any other boleto.
	ISPB string `json:"ispb,omitempty"`

	// Type is "arrecadacao" for a boleto de arrecadação, else empty.
	Type string `json:"type,omitempty"`
	// IsArrecadacao reports whether this is a boleto de arrecadação. It is
	// left out of the JSON, where Type says the same.
	IsArrecadacao bool `json:"-"`
	// Segment is the segment of a boleto de arrecadação (1 to 7, or 9);
	// 0 for any other boleto.
	Segment int `json:"segment,omitempty"`
	// Value is the amount of a boleto de arrecadação in reais; nil for any
	// other boleto.
	Value *float64 `json:"value,omitempty"`
	// HasEffectiveValue tells whether the amount of a boleto de arrecadação
	// is in reais instead of a reference quantity; nil for any other boleto.
	HasEffectiveValue *bool `json:"hasEffectiveValue,omitempty"`
}

// GetInfo extracts the amount, due date and bank code from any boleto that
// IsValid accepts; returns nil for any other value.
//
// The fator de vencimento starts over every 9000 days. GetInfo picks the date
// near options.ReferenceDate (default: today), from 3000 days before it to 5500
// days after it, or else the closest one.
func GetInfo(value string, opts ...GetInfoOptions) *Info {
	digits, ok := readDigits(value)
	if !ok {
		return nil
	}

	if slip := parseArrecadacao(digits); slip != nil {
		reais := float64(slip.amountCents) / 100
		return &Info{
			AmountCents:       slip.amountCents,
			Type:              "arrecadacao",
			IsArrecadacao:     true,
			Segment:           slip.segment,
			Value:             &reais,
			HasEffectiveValue: &slip.hasEffectiveValue,
		}
	}

	barcode := cobrancaBarcode(digits)
	if barcode == "" {
		return nil
	}

	reference := time.Now()
	if len(opts) > 0 && !opts[0].ReferenceDate.IsZero() {
		reference = opts[0].ReferenceDate
	}
	factor, _ := strconv.Atoi(barcode[5:9])
	info := &Info{BankCode: barcode[:3], DueDate: dueDate(factor, reference)}

	if strings.HasPrefix(barcode, ispbOnlyPrefix) {
		info.ISPB = barcode[11:19]
	} else {
		info.AmountCents, _ = strconv.ParseInt(barcode[9:19], 10, 64)
	}
	return info
}

// dueDate returns the date a fator de vencimento stands for near reference.
func dueDate(factor int, reference time.Time) *time.Time {
	if factor < minFactor {
		return nil
	}
	year, month, day := reference.Date()
	midnight := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	today := int((midnight.Unix() - febrabanBaseDate.Unix()) / (24 * 60 * 60))

	// The candidates are the last date up to the reference date, never before
	// the first cycle, and the next one.
	days := factor
	if today > factor {
		days += (today - factor) / factorCycle * factorCycle
	}
	next := days + factorCycle
	inRange := today-days <= daysBefore && days-today <= daysAfter
	if !inRange && (next-today <= daysAfter || next-today < today-days) {
		days = next
	}

	date := febrabanBaseDate.AddDate(0, 0, days)
	return &date
}
