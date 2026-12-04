package main

import "testing"

func TestVersionString(t *testing.T) {
	tests := []struct {
		version string
		want    string
	}{
		{version: "1.2.3", want: "clidle 1.2.3"},
		{version: "0.1.0-rc1", want: "clidle 0.1.0-rc1"},
	}

	orig := version
	defer func() { version = orig }()

	for _, tt := range tests {
		version = tt.version
		if got := versionString(); got != tt.want {
			t.Errorf("versionString() with version %q = %q, want %q", tt.version, got, tt.want)
		}
	}
}
