package resources

import (
	"testing"
)

func TestParseMemory(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    uint64
		wantErr bool
	}{
		{"bytes", "1024", 1024, false},
		{"kilobytes", "1K", 1024, false},
		{"megabytes", "512M", 512 * 1024 * 1024, false},
		{"gigabytes", "8G", 8 * 1024 * 1024 * 1024, false},
		{"terabytes", "1T", 1024 * 1024 * 1024 * 1024, false},
		{"float megabytes", "1.5M", uint64(1.5 * 1024 * 1024), false},
		{"lowercase", "100m", 100 * 1024 * 1024, false},
		{"with space", "100 M", 100 * 1024 * 1024, false},
		{"empty", "", 0, true},
		{"invalid unit", "100X", 0, true},
		{"no number", "MB", 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseMemory(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseMemory(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("ParseMemory(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestFormatMemory(t *testing.T) {
	tests := []struct {
		name  string
		bytes uint64
		want  string
	}{
		{"bytes", 512, "512B"},
		{"kilobytes", 2048, "2.00K"},
		{"megabytes", 100 * 1024 * 1024, "100.00M"},
		{"gigabytes", 4 * 1024 * 1024 * 1024, "4.00G"},
		{"terabytes", 2 * 1024 * 1024 * 1024 * 1024, "2.00T"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FormatMemory(tt.bytes)
			if got != tt.want {
				t.Errorf("FormatMemory(%d) = %q, want %q", tt.bytes, got, tt.want)
			}
		})
	}
}

func TestCPUQuota(t *testing.T) {
	tests := []struct {
		name        string
		cores       float64
		wantQuota   int64
		wantPeriod  int64
	}{
		{"1 core", 1.0, 100000, 100000},
		{"2 cores", 2.0, 200000, 100000},
		{"half core", 0.5, 50000, 100000},
		{"unlimited", 0, -1, 100000},
		{"negative", -1, -1, 100000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotQuota, gotPeriod := CPUQuota(tt.cores)
			if gotQuota != tt.wantQuota {
				t.Errorf("CPUQuota(%f) quota = %d, want %d", tt.cores, gotQuota, tt.wantQuota)
			}
			if gotPeriod != tt.wantPeriod {
				t.Errorf("CPUQuota(%f) period = %d, want %d", tt.cores, gotPeriod, tt.wantPeriod)
			}
		})
	}
}

