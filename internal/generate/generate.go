// Package generate has what the generators of the embedded data files share.
// Each subdirectory is the command that builds one table from its official
// source; run it with "go generate ./<package>". It is internal: nothing here
// is part of the module API.
package generate

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/text/encoding/charmap"
)

const (
	attempts = 3
	// maxBody bounds a download, so that a broken source cannot exhaust the
	// memory. The largest one today has less than 3 MB.
	maxBody = 64 << 20
)

// retryDelay is multiplied by the number of the attempt that failed.
var retryDelay = time.Second

var client = &http.Client{Timeout: time.Minute}

// Run runs a generator and exits with status 1 when it fails.
func Run(generator func() error) {
	if err := generator(); err != nil {
		fmt.Fprintln(os.Stderr, "generate:", err)
		os.Exit(1)
	}
}

// Fetch downloads url. Network errors, 429 and 5xx are retried; any other
// status than 200 and an empty body are errors.
func Fetch(url string, cookies ...*http.Cookie) ([]byte, error) {
	var err error
	for attempt := 1; attempt <= attempts; attempt++ {
		var body []byte
		var retry bool
		if body, retry, err = fetch(url, cookies); err == nil {
			return body, nil
		}
		if !retry {
			break
		}
		if attempt < attempts {
			time.Sleep(retryDelay * time.Duration(attempt))
		}
	}
	return nil, fmt.Errorf("download of %s: %w", url, err)
}

func fetch(url string, cookies []*http.Cookie) (body []byte, retry bool, err error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, false, err
	}
	for _, cookie := range cookies {
		req.AddCookie(cookie)
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		busy := res.StatusCode == http.StatusTooManyRequests || res.StatusCode >= http.StatusInternalServerError
		return nil, busy, errors.New("status " + res.Status)
	}
	body, err = io.ReadAll(io.LimitReader(res.Body, maxBody+1))
	switch {
	case err != nil:
		return nil, true, err
	case len(body) == 0:
		return nil, true, errors.New("empty body")
	case len(body) > maxBody:
		return nil, false, fmt.Errorf("body over %d bytes", maxBody)
	}
	return body, false, nil
}

// Latin1 decodes a file published in ISO-8859-1, read as its superset
// Windows-1252, the way browsers do.
func Latin1(raw []byte) (string, error) {
	text, err := charmap.Windows1252.NewDecoder().Bytes(raw)
	return string(text), err
}

// Collapse trims text and turns every run of whitespace into one space.
func Collapse(text string) string {
	return strings.Join(strings.Fields(text), " ")
}

// Load reads the JSON file at path into file.
func Load(path string, file interface{}) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(raw, file); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

// Write writes file as JSON to path, indented by indent ("" for one line).
// count is the number of entries read from the source: below minimum the
// source most likely changed its layout, so nothing is written. The file is
// replaced at once, so a failure never leaves half a table behind.
func Write(path string, file interface{}, indent string, count, minimum int) error {
	if minimum < 1 {
		return fmt.Errorf("%s: the minimum has to be at least 1", path)
	}
	if count < minimum {
		return fmt.Errorf("%s not written: %d entries, below the %d of a complete table; the source probably changed", path, count, minimum)
	}
	var content bytes.Buffer
	encoder := json.NewEncoder(&content)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", indent)
	if err := encoder.Encode(file); err != nil {
		return err
	}

	current, err := os.ReadFile(path)
	if err == nil && bytes.Equal(current, content.Bytes()) {
		fmt.Printf("%s: %d entries, unchanged\n", path, count)
		return nil
	}
	temporary, err := os.CreateTemp(filepath.Dir(path), ".generate-*")
	if err != nil {
		return err
	}
	defer os.Remove(temporary.Name())
	_, err = temporary.Write(content.Bytes())
	if err = errors.Join(err, temporary.Chmod(0o644), temporary.Close()); err != nil {
		return err
	}
	if err := os.Rename(temporary.Name(), path); err != nil {
		return err
	}
	fmt.Printf("%s: %d entries, updated\n", path, count)
	return nil
}
