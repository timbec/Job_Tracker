package cmd

import "testing"

func TestParseSinceDays(t *testing.T) {
	tests := []struct {
		value   string
		want    int
		wantErr bool
	}{
		{value: "", want: 0},
		{value: "30d", want: 30},
		{value: "1d", want: 1},
		{value: "0d", wantErr: true},
		{value: "-2d", wantErr: true},
		{value: "30", wantErr: true},
		{value: "xd", wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.value, func(t *testing.T) {
			got, err := parseSinceDays(test.value)
			if (err != nil) != test.wantErr {
				t.Fatalf("parseSinceDays(%q) error = %v, wantErr %t", test.value, err, test.wantErr)
			}
			if err == nil && got != test.want {
				t.Fatalf("parseSinceDays(%q) = %d, want %d", test.value, got, test.want)
			}
		})
	}
}
