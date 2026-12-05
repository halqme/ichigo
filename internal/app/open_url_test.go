package app

import "testing"

func TestTranslateURL(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want string
		ok   bool
	}{
		{"valid", "ichigo://translate?text=hello", "hello", true},
		{"percent-encoded Japanese", "ichigo://translate?text=%E3%81%93%E3%82%93%E3%81%AB%E3%81%A1%E3%81%AF", "こんにちは", true},
		{"plus is a space", "ichigo://translate?text=a+b", "a b", true},
		{"escaped plus", "ichigo://translate?text=a%2Bb", "a+b", true},
		{"scheme is case-insensitive", "ICHIGO://translate?text=hi", "hi", true},
		{"empty text", "ichigo://translate?text=", "", false},
		{"blank text", "ichigo://translate?text=%20%20", "", false},
		{"missing text", "ichigo://translate", "", false},
		{"other param only", "ichigo://translate?lang=en", "", false},
		{"other host", "ichigo://open?path=%2Fetc%2Fhosts", "", false},
		{"other path", "ichigo://translate/extra?text=hi", "", false},
		{"other scheme", "https://translate?text=hi", "", false},
		{"garbage", "%%%", "", false},
		{"empty", "", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := translateURL(tt.raw)
			if got != tt.want || ok != tt.ok {
				t.Errorf("translateURL(%q) = (%q, %v), want (%q, %v)", tt.raw, got, ok, tt.want, tt.ok)
			}
		})
	}
}
