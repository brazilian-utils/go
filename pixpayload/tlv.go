package pixpayload

import (
	"fmt"
	"unicode/utf16"

	"github.com/brazilian-utils/go/helpers"
)

// parseTLV parses a flat sequence of {2-digit ID}{2-digit length}{value}
// entries into the value of each ID. Returns nil when the string is malformed,
// or has an empty value or a repeated ID.
//
// The lengths count UTF-16 units, as in brazilian-utils/javascript; in a payload
// written with ASCII only, as the standard asks for, they are bytes.
func parseTLV(s string) map[string]string {
	units := utf16.Encode([]rune(s))
	fields := map[string]string{}
	for len(units) > 0 {
		if len(units) < 4 {
			return nil
		}
		header := string(utf16.Decode(units[:4]))
		if !helpers.IsDigits(header) {
			return nil
		}
		id := header[:2]
		end := 4 + int(header[2]-'0')*10 + int(header[3]-'0')
		if _, repeated := fields[id]; repeated || end == 4 || end > len(units) {
			return nil
		}
		fields[id] = string(utf16.Decode(units[4:end]))
		units = units[end:]
	}
	return fields
}

// size is the length of a value in the units of parseTLV.
func size(value string) int {
	return len(utf16.Encode([]rune(value)))
}

// field writes one TLV entry.
func field(id, value string) string {
	return fmt.Sprintf("%s%02d%s", id, len(value), value)
}

// crc16CCITT computes the CRC-16/CCITT-FALSE checksum (poly 0x1021,
// init 0xFFFF, no reflection, no final XOR) used by the EMV QR Code
// standard.
func crc16CCITT(s string) uint16 {
	var crc uint16 = 0xFFFF
	for i := 0; i < len(s); i++ {
		crc ^= uint16(s[i]) << 8
		for j := 0; j < 8; j++ {
			if crc&0x8000 != 0 {
				crc = (crc << 1) ^ 0x1021
			} else {
				crc = crc << 1
			}
		}
	}
	return crc
}
