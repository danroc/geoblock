package config

import (
	"net/http"

	"github.com/danroc/geoblock/internal/ipinfo"
)

// Policy is an access control decision: allow or deny.
type Policy string

// Accepted policy values.
const (
	PolicyAllow Policy = "allow"
	PolicyDeny  Policy = "deny"
)

// Valid reports whether p is a known policy.
func (p Policy) Valid() bool { return p == PolicyAllow || p == PolicyDeny }

// String returns the policy as a string.
func (p Policy) String() string { return string(p) }

// Method is an HTTP method accepted in access control rules.
type Method string

// Valid reports whether m is accepted in access control rules.
func (m Method) Valid() bool {
	switch m {
	case http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut,
		http.MethodDelete, http.MethodPatch:
		return true
	default:
		return false
	}
}

// String returns the method as a string.
func (m Method) String() string { return string(m) }

// AccessControlRule represents an access control rule.
type AccessControlRule struct {
	Policy            Policy               `yaml:"policy"                       validate:"required,policy"`
	Networks          []CIDR               `yaml:"networks,omitempty"`
	Domains           []string             `yaml:"domains,omitempty"            validate:"dive,domain"`
	Methods           []Method             `yaml:"methods,omitempty"            validate:"dive,method"`
	Countries         []ipinfo.CountryCode `yaml:"countries,omitempty"          validate:"dive,iso3166_1_alpha2"`
	AutonomousSystems []ipinfo.ASN         `yaml:"autonomous_systems,omitempty" validate:"dive,gt=0"`
}

// HasConditions reports whether the rule has at least one condition.
func (r AccessControlRule) HasConditions() bool {
	return len(r.Networks) > 0 || len(r.Domains) > 0 ||
		len(r.Methods) > 0 || len(r.Countries) > 0 ||
		len(r.AutonomousSystems) > 0
}

// AccessControl represents the access control configuration.
type AccessControl struct {
	DefaultPolicy Policy              `yaml:"default_policy" validate:"required,policy"`
	Rules         []AccessControlRule `yaml:"rules"          validate:"dive"`
}

// Configuration represents the configuration of the application.
type Configuration struct {
	AccessControl AccessControl `yaml:"access_control"`
}
