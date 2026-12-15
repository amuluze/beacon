package schema

import "testing"

func TestValidateUsageRange(t *testing.T) {
	cases := []struct {
		name    string
		start   int64
		end     int64
		wantErr bool
	}{
		{"empty range preserves legacy behavior", 0, 0, false},
		{"epoch start remains accepted", 0, 3_000, false},
		{"valid hour", 1_700_000_000, 1_700_003_600, false},
		{"valid seven days", 1_700_000_000, 1_700_000_000 + MaxUsageWindowSeconds, false},
		{"negative start", -1, 1_700_003_600, true},
		{"missing end", 1_700_000_000, 0, true},
		{"reversed", 1_700_003_600, 1_700_000_000, true},
		{"equal", 1_700_000_000, 1_700_000_000, true},
		{"too wide", 1_700_000_000, 1_700_000_000 + MaxUsageWindowSeconds + 1, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateUsageRange(tc.start, tc.end)
			if (err != nil) != tc.wantErr {
				t.Fatalf("ValidateUsageRange(%d, %d) err = %v, wantErr %v", tc.start, tc.end, err, tc.wantErr)
			}
		})
	}
}
