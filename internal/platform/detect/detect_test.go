package detect

import (
	"runtime"
	"testing"
)

func TestDetect(t *testing.T) {
	platform, err := Detect()
	if err != nil {
		t.Fatalf("Detect() error = %v", err)
	}

	// Should match current runtime
	if platform.OS != runtime.GOOS {
		t.Errorf("platform.OS = %q, want %q", platform.OS, runtime.GOOS)
	}

	if platform.Arch != runtime.GOARCH {
		t.Errorf("platform.Arch = %q, want %q", platform.Arch, runtime.GOARCH)
	}

	// Platform-specific checks
	switch platform.OS {
	case "linux":
		if !platform.CanIsolate {
			t.Error("Linux should support isolation")
		}
	case "darwin", "windows":
		if platform.CanIsolate {
			t.Errorf("%s should not support native isolation", platform.OS)
		}
	}
}

func TestIsSupported(t *testing.T) {
	// Current platform should be supported
	supported := IsSupported()

	// We support linux (amd64/arm64), darwin (arm64), windows (amd64)
	expectedSupport := false
	switch runtime.GOOS {
	case "linux":
		expectedSupport = runtime.GOARCH == "amd64" || runtime.GOARCH == "arm64"
	case "darwin":
		expectedSupport = runtime.GOARCH == "arm64"
	case "windows":
		expectedSupport = runtime.GOARCH == "amd64"
	}

	if supported != expectedSupport {
		t.Errorf("IsSupported() = %v, want %v (OS=%s, Arch=%s)",
			supported, expectedSupport, runtime.GOOS, runtime.GOARCH)
	}
}

func TestSupportedArchitectures(t *testing.T) {
	tests := []struct {
		os   string
		want []string
	}{
		{"linux", []string{"amd64", "arm64"}},
		{"darwin", []string{"arm64"}},
		{"windows", []string{"amd64"}},
		{"unsupported", nil},
	}

	for _, tt := range tests {
		t.Run(tt.os, func(t *testing.T) {
			got := SupportedArchitectures(tt.os)
			if len(got) != len(tt.want) {
				t.Errorf("SupportedArchitectures(%q) = %v, want %v", tt.os, got, tt.want)
				return
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("SupportedArchitectures(%q)[%d] = %q, want %q", tt.os, i, got[i], tt.want[i])
				}
			}
		})
	}
}

