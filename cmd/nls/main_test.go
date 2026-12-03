package main

import (
	"errors"
	"flag"
	"testing"
)

func TestParseArgs(t *testing.T) {
	tests := []struct {
		name            string
		args            []string
		wantShowVersion bool
		wantCIDR        string
		wantErr         bool
		wantHelp        bool
	}{
		{name: "--version flag", args: []string{"--version"}, wantShowVersion: true},
		{name: "-v flag", args: []string{"-v"}, wantShowVersion: true},
		{name: "CIDR arg", args: []string{"10.0.0.0/24"}, wantCIDR: "10.0.0.0/24"},
		{name: "no args", args: []string{}},
		{name: "CIDR with version flag", args: []string{"--version", "10.0.0.0/24"}, wantShowVersion: true, wantCIDR: "10.0.0.0/24"},
		{name: "help flag", args: []string{"--help"}, wantErr: true, wantHelp: true},
		{name: "unknown flag", args: []string{"--bogus"}, wantErr: true},
		{name: "too many arguments", args: []string{"10.0.0.0/24", "extra"}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotVersion, gotCIDR, err := parseArgs(tt.args)
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseArgs() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantHelp && !errors.Is(err, flag.ErrHelp) {
				t.Errorf("parseArgs() error = %v, want flag.ErrHelp", err)
			}
			if gotVersion != tt.wantShowVersion {
				t.Errorf("showVersion = %v, want %v", gotVersion, tt.wantShowVersion)
			}
			if gotCIDR != tt.wantCIDR {
				t.Errorf("cidr = %q, want %q", gotCIDR, tt.wantCIDR)
			}
		})
	}
}
