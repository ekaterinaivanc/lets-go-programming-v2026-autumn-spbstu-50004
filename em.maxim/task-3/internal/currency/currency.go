package currency

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/text/encoding/ianaindex"
)

const (
	dirPerm fsFileMode = 0o750

	filePerm = 0o600

	floatBits = 64
)

type fsFileMode = os.FileMode

type valCurs struct {
	Items []Rate `xml:"Valute"`
}

type Rate struct {
	NumCode  int     `json:"num_code"  xml:"NumCode"`
	CharCode string  `json:"char_code" xml:"CharCode"`
	RawValue string  `json:"-"         xml:"Value"`
	Value    float64 `json:"value"     xml:"-"`
}

func charsetReader(charset string, input io.Reader) (io.Reader, error) {
	enc, err := ianaindex.MIME.Encoding(charset)
	if err != nil {
		return nil, fmt.Errorf("resolve charset %q: %w", charset, err)
	}

	if enc == nil {
		return input, nil
	}

	return enc.NewDecoder().Reader(input), nil
}

func ParseXML(data []byte) ([]Rate, error) {
	var feed valCurs

	decoder := xml.NewDecoder(bytes.NewReader(data))
	decoder.CharsetReader = charsetReader

	if err := decoder.Decode(&feed); err != nil {
		return nil, fmt.Errorf("decode xml: %w", err)
	}

	rates := make([]Rate, 0, len(feed.Items))

	for i := range feed.Items {
		item := feed.Items[i]
		item.CharCode = strings.TrimSpace(item.CharCode)

		prepared := strings.ReplaceAll(strings.TrimSpace(item.RawValue), ",", ".")

		val, err := strconv.ParseFloat(prepared, floatBits)
		if err != nil {
			return nil, fmt.Errorf("parse valute value: %w", err)
		}

		item.Value = val
		rates = append(rates, item)
	}

	sort.Slice(rates, func(i, j int) bool {
		return rates[i].Value > rates[j].Value
	})

	return rates, nil
}

func SaveJSON(outPath string, rates []Rate) error {
	dir := filepath.Dir(outPath)

	if err := os.MkdirAll(dir, dirPerm); err != nil {
		return fmt.Errorf("create output dir: %w", err)
	}

	encoded, err := json.MarshalIndent(rates, "", "    ")
	if err != nil {
		return fmt.Errorf("marshal json: %w", err)
	}

	if err := os.WriteFile(outPath, encoded, filePerm); err != nil {
		return fmt.Errorf("write json file: %w", err)
	}

	return nil
}
