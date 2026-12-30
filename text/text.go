// Package text implements Brazilian-Portuguese-aware text helpers:
// capitalizing names/addresses and removing diacritics.
package text

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// RemoveAccents removes diacritical marks (accents, tildes, cedillas)
// from a string: every character is decomposed (Unicode NFD) and every
// combining mark (general category M) is dropped, so accents from any
// script go.
func RemoveAccents(value string) string {
	decomposed := norm.NFD.String(value)
	var b strings.Builder
	b.Grow(len(decomposed))
	for _, r := range decomposed {
		if unicode.Is(unicode.M, r) {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

func wordSet(words ...string) map[string]bool {
	set := make(map[string]bool, len(words))
	for _, word := range words {
		set[word] = true
	}
	return set
}

// defaultPrepositions stay lower case between two words.
var defaultPrepositions = wordSet(
	"a", "ao", "aos", "à", "às", "ante", "após", "até", "com", "da", "das",
	"de", "do", "dos", "del", "della", "den", "der", "di", "du", "e", "em",
	"na", "nas", "no", "nos", "num", "numa", "o", "para", "pela", "pelas",
	"pelo", "pelos", "perante", "por", "sem", "sob", "sobre", "van", "von",
)

// companyDesignations are also the only words that keep a trailing
// designation before them in upper case. "SA" without punctuation is
// intentionally absent: it may be the surname "Sá".
var companyDesignations = wordSet(
	"CIA", "EIRELI", "EPP", "LTDA", "ME", "MEI", "S.A", "S.A.", "S.S.",
	"S/A", "S/S", "SCP",
)

// trailingDesignation is only upper-cased as the last word or right before
// another company designation: elsewhere it is the pronoun "me".
const trailingDesignation = "ME"

// defaultDesignations are upper-cased in full: the company designations,
// the document abbreviations and the roman numerals from II to XXXIX, but
// "VI", the same as the verb form "vi".
var defaultDesignations = func() map[string]bool {
	set := wordSet(
		"CEP", "CNPJ", "CPF", "RG", "UF",
		"II", "III", "IV", "VII", "VIII", "IX",
		"XI", "XII", "XIII", "XIV", "XV", "XVI", "XVII", "XVIII", "XIX",
		"XX", "XXI", "XXII", "XXIII", "XXIV", "XXV", "XXVI", "XXVII", "XXVIII", "XXIX",
		"XXX", "XXXI", "XXXII", "XXXIII", "XXXIV", "XXXV", "XXXVI", "XXXVII", "XXXVIII", "XXXIX",
	)
	for word := range companyDesignations {
		set[word] = true
	}
	return set
}()

var brazilianUFs = wordSet(
	"AC", "AL", "AP", "AM", "BA", "CE", "DF", "ES", "GO", "MA", "MT", "MS",
	"MG", "PA", "PB", "PR", "PE", "PI", "RJ", "RN", "RS", "RO", "RR", "SC",
	"SP", "SE", "TO",
)

// ufSeparators come between a city and its state at the end of an address.
var ufSeparators = []string{" - ", " – ", ", "}

// CapitalizeOptions controls Capitalize. The case of the words in both
// lists is ignored.
type CapitalizeOptions struct {
	// Prepositions, when non-nil, replaces the default list of words that
	// stay lower case between two other words.
	Prepositions map[string]bool
	// Designations, when non-nil, replaces the default list of words that
	// are upper-cased in full.
	Designations map[string]bool
}

// foldWords returns the words of a set in the case fold gives them.
func foldWords(words map[string]bool, fold func(string) string) map[string]bool {
	set := make(map[string]bool, len(words))
	for word, in := range words {
		if in {
			set[fold(word)] = true
		}
	}
	return set
}

const apostrophes = "'’‘"

// punctuation has the separators kept as they are, one token each.
const punctuation = "-/" + apostrophes + `(){}[]"“”:;,`

func isSpace(r rune) bool {
	return unicode.IsSpace(r) && r != '\u0085' || r == '\ufeff'
}

// token is a word, a run of whitespace (written as one space) or a single
// punctuation mark.
type token struct {
	text   string
	isWord bool
}

func (t token) isOneOf(marks string) bool {
	return !t.isWord && strings.Contains(marks, t.text)
}

func tokenize(value string) []token {
	var tokens []token
	inWord, inSpace := false, false
	for _, r := range strings.TrimFunc(value, isSpace) {
		space := isSpace(r)
		mark := strings.ContainsRune(punctuation, r)
		switch {
		case space && !inSpace:
			tokens = append(tokens, token{text: " "})
		case mark:
			tokens = append(tokens, token{text: string(r)})
		case !space && inWord:
			tokens[len(tokens)-1].text += string(r)
		case !space:
			tokens = append(tokens, token{text: string(r), isWord: true})
		}
		inWord, inSpace = !space && !mark, space
	}
	return tokens
}

// nextWord returns the index of the first word after index, or len(tokens).
func nextWord(tokens []token, index int) int {
	for i := index + 1; i < len(tokens); i++ {
		if tokens[i].isWord {
			return i
		}
	}
	return len(tokens)
}

// lookAhead returns the word after index, whole when it is a designation
// written with a slash ("S/A"), and whether only whitespace, hyphens,
// slashes and apostrophes come before it. The word is "" when there is none.
func lookAhead(tokens []token, index int) (next string, joined bool) {
	position := nextWord(tokens, index)
	if position == len(tokens) {
		return "", false
	}
	joined = true
	for _, t := range tokens[index+1 : position] {
		joined = joined && t.isOneOf(" -/"+apostrophes)
	}
	next = tokens[position].text
	if position+1 < len(tokens) && tokens[position+1].text == "/" {
		end := min(nextWord(tokens, position)+1, len(tokens))
		for _, t := range tokens[position+1 : end] {
			next += t.text
		}
	}
	return next, joined
}

// Capitalize capitalizes a string the way a Brazilian name, company name or
// address is written: the first letter of each word, with prepositions and
// articles kept lower case between two words, company designations, document
// abbreviations and roman numerals upper-cased, a state code upper-cased
// after a '/' or at the end of an address ("São Paulo - SP"), and the "d" of
// "d'Oeste" lower-cased. The surrounding whitespace is removed and each inner
// run of it becomes one space.
func Capitalize(value string, opts ...CapitalizeOptions) string {
	prepositions := defaultPrepositions
	designations := defaultDesignations
	if len(opts) > 0 {
		if opts[0].Prepositions != nil {
			prepositions = foldWords(opts[0].Prepositions, strings.ToLower)
		}
		if opts[0].Designations != nil {
			designations = foldWords(opts[0].Designations, strings.ToUpper)
		}
	}

	tokens := tokenize(value)
	var output []string
	firstWord := true

	for i, t := range tokens {
		if !t.isWord {
			output = append(output, t.text)
			continue
		}

		lower, upper := strings.ToLower(t.text), strings.ToUpper(t.text)
		next, joined := lookAhead(tokens, i)
		afterApostrophe := i > 0 && tokens[i-1].isOneOf(apostrophes)
		beforeApostrophe := i+2 < len(tokens) && tokens[i+1].isOneOf(apostrophes) && tokens[i+2].isWord

		// "S/A" and "S/S" are three tokens, the first two already written.
		written := output[max(len(output)-2, 0):]
		designation := strings.ToUpper(strings.Join(written, "")) + upper

		switch {
		case len(written) > 0 && designations[designation]:
			output = append(output[:len(output)-len(written)], designation)
		case afterApostrophe && utf8.RuneCountInString(lower) == 1, // "Bob's"
			beforeApostrophe && lower == "d", // "d'Oeste"
			!firstWord && joined && prepositions[lower]:
			output = append(output, lower)
		case designations[upper] && isDesignationPosition(tokens, i, output, next, joined, designations),
			brazilianUFs[upper] && isStatePosition(output, next):
			output = append(output, upper)
		default:
			output = append(output, titleCaseWord(t.text))
		}
		firstWord = false
	}

	return strings.Join(output, "")
}

// isDesignationPosition tells whether the designation at index is upper
// case there, given what is already written and what lookAhead returned.
func isDesignationPosition(tokens []token, index int, output []string, next string, joined bool, designations map[string]bool) bool {
	if strings.ToUpper(tokens[index].text) != trailingDesignation {
		return true
	}
	// "diga-me": the pronoun, unless it follows a designation ("ltda-me").
	if index > 0 && tokens[index-1].isOneOf("-"+apostrophes) {
		written := output[:len(output)-1]
		if len(written) == 0 || !companyDesignations[strings.ToUpper(written[len(written)-1])] {
			return false
		}
	}
	next = strings.ToUpper(next)
	return next == "" || joined && companyDesignations[next] && designations[next]
}

// isStatePosition tells whether a state code is one, and not an ordinary
// word, after what is already written.
func isStatePosition(output []string, next string) bool {
	if len(output) > 0 && output[len(output)-1] == "/" {
		return true
	}
	if next != "" {
		return false
	}
	written := strings.Join(output[max(len(output)-3, 0):], "")
	for _, separator := range ufSeparators {
		if strings.HasSuffix(written, separator) {
			return true
		}
	}
	return false
}

// titleCaseWord upper-cases the first rune (if it is a letter) and
// lower-cases the rest.
func titleCaseWord(word string) string {
	first, size := utf8.DecodeRuneInString(word)
	return string(unicode.ToUpper(first)) + strings.ToLower(word[size:])
}
