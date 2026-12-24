// Command cbo adds to cbo/data.json the occupations of the official CBO 2002
// table it does not have yet.
//
// cbo2002-ocupacao.csv is "CBO2002 - Ocupacao.csv" of the archive "Estrutura
// CBO (CSV)" the Ministério do Trabalho e Emprego serves at
// https://cbo.mte.gov.br/cbosite/pages/downloads.jsf (files dated 10/07/2026),
// byte for byte. The site asks for a reCAPTCHA, so no command can download it:
// download a new release by hand, replace the file and review the change.
//
// Nothing the package already has is changed: the codes the official table
// dropped and the titles it words in another way stay as they are, and the
// command prints how many there are.
package main

import (
	_ "embed"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/brazilian-utils/go/internal/generate"
)

//go:embed cbo2002-ocupacao.csv
var occupations []byte

const (
	header = "CODIGO;TITULO"
	// minimum is just below the 2725 occupations of the file.
	minimum = 2600
	added   = "Occupations added since: https://cbo.mte.gov.br/cbosite/pages/downloads.jsf (\"Estrutura CBO (CSV)\", MTE), files dated 10/07/2026, kept in internal/generate/cbo."
)

var codeRegex = regexp.MustCompile(`^\d{6}$`)

type entry struct {
	Code        string `json:"code"`
	Description string `json:"description"`
}

type file struct {
	Source    []string `json:"source"`
	FetchedAt string   `json:"fetchedAt"`
	Coverage  string   `json:"coverage"`
	Note      string   `json:"note"`
	Count     int      `json:"count"`
	Data      []entry  `json:"data"`
}

func main() { generate.Run(run) }

func run() error {
	official, err := parse(occupations)
	if err != nil {
		return err
	}
	if len(official) < minimum {
		return fmt.Errorf("the CBO CSV has %d occupations, below %d", len(official), minimum)
	}
	var table file
	if err := generate.Load("data.json", &table); err != nil {
		return err
	}
	if len(table.Source) < 2 {
		return errors.New("data.json has no source")
	}
	data, dropped, reworded := merge(table.Data, official)
	if len(data) != len(table.Data) {
		table.FetchedAt = time.Now().UTC().Format(time.DateOnly)
	}
	// The first two sources are the ones of the original table.
	table.Source = append(table.Source[:2:2], added)
	table.Count, table.Data = len(data), data
	if err := generate.Write("data.json", table, "", len(data), minimum); err != nil {
		return err
	}
	fmt.Printf("kept: %d codes the official table dropped, %d titles it words in another way\n", dropped, reworded)
	return nil
}

func parse(raw []byte) ([]entry, error) {
	text, err := generate.Latin1(raw)
	if err != nil {
		return nil, err
	}
	lines := strings.Split(text, "\n")
	if strings.TrimSpace(lines[0]) != header {
		return nil, fmt.Errorf("the header of the CBO CSV is not %q", header)
	}
	var data []entry
	for _, line := range lines[1:] {
		if strings.TrimSpace(line) == "" {
			continue
		}
		code, title, _ := strings.Cut(line, ";")
		code, title = strings.TrimSpace(code), strings.TrimSpace(title)
		if !codeRegex.MatchString(code) || title == "" {
			return nil, fmt.Errorf("unexpected row %q in the CBO CSV", line)
		}
		data = append(data, entry{code, title})
	}
	return data, nil
}

// merge adds to current the official entries with other codes.
func merge(current, official []entry) (data []entry, dropped, reworded int) {
	titles := map[string]string{}
	for _, e := range current {
		titles[e.Code] = e.Description
	}
	data = slices.Clone(current)
	dropped = len(current)
	for _, e := range official {
		title, exists := titles[e.Code]
		if !exists {
			data = append(data, e)
			titles[e.Code] = e.Description
			continue
		}
		dropped--
		if title != e.Description {
			reworded++
		}
	}
	slices.SortFunc(data, func(a, b entry) int { return strings.Compare(a.Code, b.Code) })
	return data, dropped, reworded
}
