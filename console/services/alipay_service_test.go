package services

import "testing"

func TestParseAmountToCents(t *testing.T) {
	cases := []struct {
		in      string
		want    int
		wantErr bool
	}{
		{"0", 0, false},
		{"0.00", 0, false},
		{"1", 100, false},
		{"1.2", 120, false},
		{"1.23", 123, false},
		{"001.23", 123, false},
		{"1.234", 0, true},
		{"", 0, true},
		{"-1.00", 0, true},
		{"abc", 0, true},
		{"1.", 100, false},
		{".1", 10, false},
	}
	for _, tc := range cases {
		got, err := ParseAmountToCents(tc.in)
		if tc.wantErr {
			if err == nil {
				t.Fatalf("expected error for %q, got nil", tc.in)
			}
			continue
		}
		if err != nil {
			t.Fatalf("unexpected error for %q: %v", tc.in, err)
		}
		if got != tc.want {
			t.Fatalf("ParseAmountToCents(%q) = %d, want %d", tc.in, got, tc.want)
		}
	}
}
