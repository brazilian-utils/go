package cnpj

import "github.com/brazilian-utils/go/helpers"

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

// GetInfo parses a CNPJ into its fields; returns nil when it is not valid
// (same rules as IsValid).
func GetInfo(value string, opts ...GetInfoOptions) *Info {
	var o GetInfoOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	if !IsValid(value, IsValidOptions(o)) {
		return nil
	}

	cnpj := helpers.OnlyAlphanumeric(value)
	branch := cnpj[8:12]
	return &Info{
		Root:                  cnpj[:8],
		Branch:                branch,
		CheckDigits:           cnpj[12:],
		IsInitialHeadquarters: branch == initialHeadquartersBranch,
	}
}
