package cnpj

import (
	"regexp"
	"strings"

	"github.com/brazilian-utils/go/helpers"
)

// cnpjRegex accepts the characters with any of the usual separators
// between the groups of the mask.
var cnpjRegex = regexp.MustCompile(`(?i)^[0-9A-Z]{2}` + helpers.Separators + `[0-9A-Z]{3}` + helpers.Separators +
	`[0-9A-Z]{3}` + helpers.Separators + `[0-9A-Z]{4}` + helpers.Separators + `\d{2}$`)

const initialHeadquartersBranch = "0001"

// GetInfoOptions controls GetInfo.
type GetInfoOptions struct {
	// Version selects the accepted format: 1 (default) numeric only,
	// 2 also accepts the alphanumeric CNPJ. Any other value is read as 1.
	Version int
}

// Info is the parsed CNPJ.
type Info struct {
	// Root (raiz) is the first 8 characters, shared by every establishment
	// of the entity.
	Root string `json:"root"`
	// Branch (número de ordem) is the 4 characters of the establishment.
	Branch      string `json:"branch"`
	CheckDigits string `json:"checkDigits"`
	// IsInitialHeadquarters reports whether the branch is "0001", the
	// headquarters when the entity was registered. The headquarters may
	// have moved to another branch since.
	IsInitialHeadquarters bool `json:"isInitialHeadquarters"`
}

// GetInfo parses a CNPJ into its fields; returns nil when it is not valid.
// It is stricter than IsValid about the format: only whitespace, '.', '-'
// and '/' between the groups are accepted, not any character anywhere, and
// repeated digits are rejected in both versions.
func GetInfo(value string, opts ...GetInfoOptions) *Info {
	if !cnpjRegex.MatchString(strings.TrimSpace(value)) {
		return nil
	}
	cnpj := helpers.OnlyAlphanumeric(value)

	version := 1
	if !helpers.IsDigits(cnpj) {
		if len(opts) == 0 || opts[0].Version != 2 {
			return nil
		}
		version = 2
	}
	if !IsValid(cnpj, IsValidOptions{Version: version}) {
		return nil
	}

	branch := cnpj[8:12]
	return &Info{
		Root:                  cnpj[:8],
		Branch:                branch,
		CheckDigits:           cnpj[12:],
		IsInitialHeadquarters: branch == initialHeadquartersBranch,
	}
}
