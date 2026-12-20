package cli

import (
	"strings"
	"testing"
)

func TestValidatePort(t *testing.T) {
	tests := []struct {
		port    int
		wantErr bool
	}{
		{22, false},
		{1, false},
		{65535, false},
		{0, true},
		{-1, true},
		{65536, true},
	}

	for _, tt := range tests {
		err := validatePort(tt.port)

		if (err != nil) != tt.wantErr {
			t.Errorf("validatePort(%d): wantErr = %t, got %v",
				tt.port, tt.wantErr, err)
		}
	}
}

func TestValidateHostname(t *testing.T) {
	tests := []struct {
		hostname string
		wantErr  bool
	}{
		{"example.com", false},
		{"dev.example.com", false},
		{"dev035.example42.com44", false},
		{"-example.com", true},
		{"example.com-", true},
		{"127.999.0.1", true},
		{strings.Repeat("a", 63), false},
		{strings.Repeat("a", 64), true},
		{strings.Repeat("abc.", 64) + "com", true},
	}

	for _, tt := range tests {
		err := validateHostname(tt.hostname)

		if (err != nil) != tt.wantErr {
			t.Errorf("validateHostname(%v): wantErr = %t, got %v",
				tt.hostname, tt.wantErr, err)
		}
	}
}

func TestValidateParseAddress(t *testing.T) {
	tests := []struct {
		address  string
		wantUser string
		wantHost string
		wantErr  bool
	}{
		{"root@example.com", "root", "example.com", false},
		{"root@127.0.0.1", "root", "127.0.0.1", false},
		{"root@::1", "root", "::1", false},
		{"root@", "", "", true},
		{"root@admin@demo.com", "", "", true},
		{"root", "", "", true},
		{"@example.com", "", "", true},
		{"root@@example.com", "", "", true},
		{"root @example.com", "", "", true},
		{"root@999.999.999.999", "", "", true},
	}

	for _, tt := range tests {
		user, host, err := parseAddress(tt.address)

		if (err != nil) != tt.wantErr ||
			(err == nil && (user != tt.wantUser || host != tt.wantHost)) {
			t.Errorf("parseAddress(%v): wantErr = %t, wantUser = %v, wantHost = %v, got err = %v, user = %v, host = %v",
				tt.address, tt.wantErr, tt.wantUser, tt.wantHost, err, user, host)
		}
	}
}
