package config_test

import (
	"testing"

	"github.com/danroc/geoblock/internal/config"
	"github.com/danroc/geoblock/internal/ipinfo"
)

func TestPolicy_Valid(t *testing.T) {
	tests := []struct {
		name  string
		input config.Policy
		want  bool
	}{
		{"allow", config.PolicyAllow, true},
		{"deny", config.PolicyDeny, true},
		{"empty", "", false},
		{"unknown", "unknown", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.input.Valid(); got != tt.want {
				t.Errorf("Policy(%q).Valid() = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestPolicy_String(t *testing.T) {
	tests := []struct {
		name  string
		input config.Policy
		want  string
	}{
		{"allow", config.PolicyAllow, "allow"},
		{"deny", config.PolicyDeny, "deny"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.input.String(); got != tt.want {
				t.Errorf("Policy(%q).String() = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestAccessControlRule_HasConditions(t *testing.T) {
	tests := []struct {
		name string
		rule config.AccessControlRule
		want bool
	}{
		{"no conditions", config.AccessControlRule{}, false},
		{
			"network",
			config.AccessControlRule{Networks: []config.CIDR{{}}},
			true,
		},
		{
			"domain",
			config.AccessControlRule{Domains: []string{"example.com"}},
			true,
		},
		{
			"method",
			config.AccessControlRule{Methods: []config.Method{"GET"}},
			true,
		},
		{
			"country",
			config.AccessControlRule{Countries: []ipinfo.CountryCode{"FR"}},
			true,
		},
		{
			"autonomous system",
			config.AccessControlRule{AutonomousSystems: []ipinfo.ASN{1234}},
			true,
		},
		{
			"combination",
			config.AccessControlRule{
				Domains:   []string{"example.com"},
				Countries: []ipinfo.CountryCode{"FR"},
			},
			true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.rule.HasConditions(); got != tt.want {
				t.Errorf("HasConditions() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMethod_Valid(t *testing.T) {
	tests := []struct {
		name  string
		input config.Method
		want  bool
	}{
		{"GET", "GET", true},
		{"HEAD", "HEAD", true},
		{"POST", "POST", true},
		{"PUT", "PUT", true},
		{"DELETE", "DELETE", true},
		{"PATCH", "PATCH", true},
		{"OPTIONS", "OPTIONS", false},
		{"lowercase get", "get", false},
		{"empty", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.input.Valid(); got != tt.want {
				t.Errorf("Method(%q).Valid() = %v, want %v",
					tt.input, got, tt.want)
			}
		})
	}
}
