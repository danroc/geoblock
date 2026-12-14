package config_test

import (
	"errors"
	"net/netip"
	"reflect"
	"strings"
	"testing"

	"github.com/danroc/geoblock/internal/config"
	"github.com/danroc/geoblock/internal/ipinfo"
)

const validConfig = `
access_control:
  default_policy: allow
  rules:
    - networks:
        - "10.0.0.0/8"
        - "127.0.0.0/8"
      domains:
        - "example.com"
        - "*.example.com"
      methods:
        - GET
        - POST
      countries:
        - US
        - FR
      autonomous_systems:
        - 1234
        - 5678
      policy: allow

    - countries:
        - DE
      policy: deny
`

const invalidLeadingDot = `
access_control:
  default_policy: allow
  rules:
    - domains:
      - ".example.com"
    policy: allow
`

const invalidWildcardLocation = `
access_control:
  default_policy: allow
  rules:
    - domains:
      - "*example.com"
    policy: allow
`

const invalidDomainChar = `
access_control:
  default_policy: allow
  rules:
    - domains:
      - "example?.com"
    policy: allow
`

const invalidLeadingDash = `
access_control:
  default_policy: allow
  rules:
    - domains:
      - "-example.com"
    policy: allow
`

const invalidTrailingDash = `
access_control:
  default_policy: allow
  rules:
    - domains:
      - "example-.com"
    policy: allow
`

const invalidDomainString = `
access_control:
  default_policy: allow
  rules:
    - domains:
      - false
    policy: allow
`

const invalidNetworkString = `
access_control:
  default_policy: allow
  rules:
    - networks:
        - "invalid-cidr"
      policy: allow
`

const invalidNetworkNumber = `
access_control:
  default_policy: allow
  rules:
    - networks:
        - 10
      policy: allow
`

const invalidNetworkRange = `
access_control:
  default_policy: allow
  rules:
    - networks:
        - 300.300.300.300/50
      policy: allow
`

const invalidPolicyValue = `
access_control:
  default_policy: invalid_policy
  rules: []
`

const missingDefaultPolicy = `
access_control:
  rules: []
`

const invalidMethodValue = `
access_control:
  default_policy: allow
  rules:
    - policy: allow
      methods:
        - INVALID_METHOD
`

const invalidCountryCode = `
access_control:
  default_policy: allow
  rules:
    - policy: allow
      countries:
        - INVALID
`

const invalidASNZero = `
access_control:
  default_policy: allow
  rules:
    - policy: allow
      autonomous_systems:
        - 0
`

const ruleWithoutConditions = `
access_control:
  default_policy: allow
  rules:
    - policy: allow
`

const ruleWithEmptyConditions = `
access_control:
  default_policy: allow
  rules:
    - policy: deny
      domains: []
      networks: []
      methods: []
      countries: []
      autonomous_systems: []
`

const noRules = `
access_control:
  default_policy: deny
  rules: []
`

const missingRules = `
access_control:
  default_policy: deny
`

const secondRuleWithoutConditions = `
access_control:
  default_policy: allow
  rules:
    - domains:
        - example.com
      policy: allow
    - policy: deny
`

func TestReadConfig_Valid(t *testing.T) {
	reader := strings.NewReader(validConfig)

	cfg, err := config.ReadConfig(reader)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := &config.Configuration{
		AccessControl: config.AccessControl{
			DefaultPolicy: "allow",
			Rules: []config.AccessControlRule{
				{
					Policy: "allow",
					Networks: []config.CIDR{
						{
							Prefix: netip.MustParsePrefix(
								"10.0.0.0/8",
							),
						},
						{
							Prefix: netip.MustParsePrefix(
								"127.0.0.0/8",
							),
						},
					},
					Domains: []string{
						"example.com",
						"*.example.com",
					},
					Methods:           []config.Method{"GET", "POST"},
					Countries:         []ipinfo.CountryCode{"US", "FR"},
					AutonomousSystems: []ipinfo.ASN{1234, 5678},
				},
				{
					Policy:            "deny",
					Networks:          nil,
					Domains:           nil,
					Methods:           nil,
					Countries:         []ipinfo.CountryCode{"DE"},
					AutonomousSystems: nil,
				},
			},
		},
	}

	if !reflect.DeepEqual(*cfg, *expected) {
		t.Errorf("expected %v, got %v", expected, cfg)
	}
}

func TestReadConfig_Err(t *testing.T) {
	tests := []struct {
		name string
		data string
	}{
		{"invalid leading dot", invalidLeadingDot},
		{"invalid wildcard location", invalidWildcardLocation},
		{"invalid domain character", invalidDomainChar},
		{"invalid leading dash", invalidLeadingDash},
		{"invalid trailing dash", invalidTrailingDash},
		{"invalid network string", invalidNetworkString},
		{"invalid network number", invalidNetworkNumber},
		{"invalid network range", invalidNetworkRange},
		{"invalid domain string", invalidDomainString},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := strings.NewReader(tt.data)
			_, err := config.ReadConfig(reader)
			if err == nil {
				t.Error("expected an error but got nil")
			}
		})
	}
}

func TestReadConfig_ValidationErrors(t *testing.T) {
	tests := []struct {
		name string
		data string
	}{
		{"invalid policy value", invalidPolicyValue},
		{"missing default policy", missingDefaultPolicy},
		{"invalid method value", invalidMethodValue},
		{"invalid country code", invalidCountryCode},
		{"zero ASN", invalidASNZero},
		{"rule without conditions", ruleWithoutConditions},
		{"rule with empty condition lists", ruleWithEmptyConditions},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := strings.NewReader(tt.data)
			_, err := config.ReadConfig(reader)
			if err == nil {
				t.Error("expected validation error but got nil")
			}
		})
	}
}

func TestReadConfig_NoRules(t *testing.T) {
	tests := []struct {
		name string
		data string
	}{
		{"empty rules list", noRules},
		{"missing rules key", missingRules},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := config.ReadConfig(strings.NewReader(tt.data))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(cfg.AccessControl.Rules) != 0 {
				t.Errorf(
					"expected no rules, got %v",
					cfg.AccessControl.Rules,
				)
			}
		})
	}
}

func TestReadConfig_ErrorRuleIndex(t *testing.T) {
	_, err := config.ReadConfig(strings.NewReader(secondRuleWithoutConditions))
	if err == nil {
		t.Fatal("expected validation error but got nil")
	}
	if !strings.Contains(err.Error(), "access_control.rules[1]") {
		t.Errorf("error %q does not name rule index 1", err)
	}
}

type errReader struct{}

func (r *errReader) Read(_ []byte) (n int, err error) {
	return 0, errors.New("read error")
}

func TestReadConfig_ErrReader(t *testing.T) {
	_, err := config.ReadConfig(&errReader{})
	if err == nil {
		t.Error("expected an error but got nil")
	}
}
