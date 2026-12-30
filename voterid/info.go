package voterid

// Info is the parsed voter ID.
type Info struct {
	SequentialNumber string `json:"sequentialNumber"`
	// FederativeUnion is the 2-digit code the TSE gives the state.
	FederativeUnion string `json:"federativeUnion"`
	// StateCode is the 2-letter code of the state; nil for a voter ID
	// issued abroad (federative union "28").
	StateCode   *string `json:"stateCode"`
	CheckDigits string  `json:"checkDigits"`
}

// GetInfo parses a voter ID into its fields; returns nil when it is not
// valid (same rules as IsValid). The leading zeros left out of the sequential
// number are written back.
func GetInfo(value string) *Info {
	digits, ok := parseValid(value)
	if !ok {
		return nil
	}

	info := &Info{
		SequentialNumber: digits[:8],
		FederativeUnion:  digits[8:10],
		CheckDigits:      digits[10:],
	}
	for state, code := range stateToFUCode {
		if code == info.FederativeUnion && state != "ZZ" {
			info.StateCode = &state
		}
	}
	return info
}
