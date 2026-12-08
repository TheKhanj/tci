package panel

import (
	"bytes"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/thekhanj/tci/internal/output"
)

var testPanelStr = `
{
  "phone": {
    "amount": 1850000,
    "payment_url": "https://my.tci.ir/bill/1234567890"
  },
  "internet": {
    "service": "استاندارد کم حجم 50 گیگ ماهانه- قرارداد 12 ماهه- 8Mb پس‌پرداخت",
    "reserved_traffic": -0.01,
    "bundled_traffic": 0.00,
    "days_remaining": 187,
    "days_total": 365,
    "expires_at": "دوشنبه 15 اسفند 1405",
    "traffic_remaining": 42.5,
    "traffic_total": 50
  },
  "account": {
    "online": true,
    "phone": "2112345678",
    "name": "علی محمدی",
    "location": {
      "country": "ایران",
      "province": "اصفهان",
      "city": "اصفهان",
      "exchange": "مرکز مخابرات نمونه"
    },
    "registration": "شنبه 12 اردیبهشت 1404",
    "subscription": "پس پرداخت",
    "credit": "0",
    "mobile": "09123456789",
    "username": "2112345678@tct1",
    "platform": "زوج سیم ADSL",
    "connection": {
      "ip": "192.0.2.42",
      "started": "1405/08/20 09:30",
      "download": "125 MB",
      "upload": "12.5 MB"
    }
  }
}
`

type testFormat struct {
	name    string
	write   func(*bytes.Buffer, []string, output.WriteOptions) error
	color   bool
	human   bool
	headers bool
}

type testCase struct {
	name    string
	format  testFormat
	headers output.HeaderSet
	opts    output.WriteOptions
}

func TestPanelOutput(t *testing.T) {
	var p Panel
	if err := json.Unmarshal([]byte(testPanelStr), &p); err != nil {
		t.Fatal(err)
	}

	rows := output.Convert([]Panel{p, p, p})
	headers := p.Headers()

	formats := []testFormat{
		{
			name: "table",
			write: func(w *bytes.Buffer, h []string, o output.WriteOptions) error {
				return output.Writer.WriteTable(w, h, rows, o)
			},
			color:   true,
			human:   true,
			headers: true,
		},
		{
			name: "csv",
			write: func(w *bytes.Buffer, h []string, o output.WriteOptions) error {
				return output.Writer.WriteCSV(w, h, rows, o)
			},
			color:   true,
			human:   true,
			headers: true,
		},
		{
			name: "tsv",
			write: func(w *bytes.Buffer, h []string, o output.WriteOptions) error {
				return output.Writer.WriteTSV(w, h, rows, o)
			},
			color:   true,
			human:   true,
			headers: true,
		},
		{
			name: "json",
			write: func(w *bytes.Buffer, _ []string, _ output.WriteOptions) error {
				return output.Writer.WriteJSON(w, rows)
			},
			color: true,
		},
		{
			name: "jsonl",
			write: func(w *bytes.Buffer, _ []string, _ output.WriteOptions) error {
				return output.Writer.WriteJSONL(w, rows)
			},
			color: true,
		},
	}

	var tests []testCase

	add := func(format testFormat, headerSet output.HeaderSet, noHeaders, color, human bool) {
		headerName := "headers"
		if noHeaders {
			headerName = "no-headers"
		}

		colorName := "no-color"
		if color {
			colorName = "color"
		}

		humanName := "raw"
		if human {
			humanName = "human"
		}

		headerSetName := "default"
		if headerSet == output.HeaderSetWide {
			headerSetName = "wide"
		}
		tests = append(tests, testCase{
			name: fmt.Sprintf(
				"%s/%s/%s/%s/%s",
				format.name, headerSetName, headerName,
				colorName, humanName,
			),
			format:  format,
			headers: headerSet,
			opts: output.WriteOptions{
				NoHeaders: noHeaders,
				FormatOptions: output.FormatOptions{
					Color:         color,
					HumanReadable: human,
				},
			},
		})
	}

	for _, format := range formats {
		for _, header := range []output.HeaderSet{
			output.HeaderSetDefault,
			output.HeaderSetWide,
		} {
			for _, color := range []bool{false, true} {
				for _, human := range []bool{false, true} {
					for _, noHeaders := range []bool{false, true} {
						if noHeaders && !format.headers {
							continue
						}
						if human && !format.human {
							continue
						}
						if color && !format.color {
							continue
						}

						add(format, header, noHeaders, color, human)
					}
				}
			}
		}
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer

			if err := tt.format.write(
				&buf,
				headers.Select(tt.headers),
				tt.opts,
			); err != nil {
				t.Fatal(err)
			}

			fmt.Print(buf.String())
		})
	}
}
