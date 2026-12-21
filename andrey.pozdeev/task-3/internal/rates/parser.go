package rates

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/net/html/charset"
)

type numCode int

func (n *numCode) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	var raw string
	if err := d.DecodeElement(&raw, &start); err != nil {
		return fmt.Errorf("decode num_code: %w", err)
	}

	raw = strings.TrimSpace(raw)
	if raw == "" {
		*n = 0

		return nil
	}

	val, err := strconv.Atoi(raw)
	if err != nil {
		return fmt.Errorf("invalid num_code %q: %w", raw, err)
	}

	*n = numCode(val)

	return nil
}

type rateValue float64

func (v *rateValue) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	var raw string
	if err := d.DecodeElement(&raw, &start); err != nil {
		return fmt.Errorf("decode value: %w", err)
	}

	normalized := strings.ReplaceAll(strings.TrimSpace(raw), ",", ".")

	val, err := strconv.ParseFloat(normalized, 64)
	if err != nil {
		return fmt.Errorf("invalid currency value %q: %w", raw, err)
	}

	*v = rateValue(val)

	return nil
}

type Rate struct {
	NumCode  numCode   `json:"num_code"  xml:"NumCode"`
	CharCode string    `json:"char_code" xml:"CharCode"`
	Value    rateValue `json:"value"     xml:"Value"`
}

type xmlValCurs struct {
	XMLName xml.Name `xml:"ValCurs"`
	Items   []Rate   `xml:"Valute"`
}

func FetchSortedRates(xmlPath string) ([]Rate, error) {
	rawBytes, err := os.ReadFile(filepath.Clean(xmlPath))
	if err != nil {
		return nil, fmt.Errorf("read xml source: %w", err)
	}

	decoder := xml.NewDecoder(bytes.NewReader(rawBytes))
	decoder.CharsetReader = charset.NewReaderLabel

	var curs xmlValCurs
	if err := decoder.Decode(&curs); err != nil {
		return nil, fmt.Errorf("decode xml structure: %w", err)
	}

	rates := curs.Items

	sort.Slice(rates, func(i, j int) bool {
		return rates[i].Value > rates[j].Value
	})

	return rates, nil
}
