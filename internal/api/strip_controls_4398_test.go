package api

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestEscapedCRLF4398(t *testing.T) {
	for name, pair := range map[string]string{"short": `\r\n`, "unicode": `\u000d\u000a`, "mixed": `\r\u000A`, "upper": `\u000D\n`} {
		t.Run(name, func(t *testing.T) {
			wire := []byte(`{"content":"Prijs 12,50` + pair + `Datum` + pair + `"}`)
			text := decodeT(t, wire)["content"]
			if text != "Prijs 12,50\r\nDatum\r\n" {
				t.Fatalf("read %q", text)
			}
			saved, err := json.Marshal(map[string]string{"content": strings.Replace(text, "12,50", "14,50", 1)})
			if err != nil {
				t.Fatal(err)
			}
			if got := decodeT(t, saved)["content"]; got != "Prijs 14,50\r\nDatum\r\n" {
				t.Fatal(got)
			}
		})
	}
}
func TestLoneCR4398(t *testing.T) {
	for wire, want := range map[string]string{`\r`: `\x0d`, `\u000D`: `\x0d`, `\r\\n`: `\x0d\n`, `\\r\\n`: `\r\n`, `\r\u001b`: `\x0d\x1b`} {
		if got := decodeT(t, []byte(`{"t":"`+wire+`"}`))["t"]; got != want {
			t.Errorf("%s -> %q", wire, got)
		}
	}
}
