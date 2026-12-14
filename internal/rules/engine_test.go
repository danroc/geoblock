package rules_test

import (
	"net/netip"
	"testing"

	"github.com/danroc/geoblock/internal/config"
	"github.com/danroc/geoblock/internal/ipinfo"
	"github.com/danroc/geoblock/internal/rules"
)

func TestEngine_Authorize(t *testing.T) {
	tests := []struct {
		name   string
		config *config.AccessControl
		query  *rules.Query
		want   bool
	}{
		{
			name: "allow by default policy",
			config: &config.AccessControl{
				Rules:         []config.AccessControlRule{},
				DefaultPolicy: config.PolicyAllow,
			},
			query: &rules.Query{
				RequestedDomain: "example.com",
			},
			want: true,
		},
		{
			name: "deny by default policy",
			config: &config.AccessControl{
				Rules:         []config.AccessControlRule{},
				DefaultPolicy: config.PolicyDeny,
			},
			query: &rules.Query{
				RequestedDomain: "example.com",
			},
			want: false,
		},
		{
			name: "allow by wildcard domain",
			config: &config.AccessControl{
				Rules: []config.AccessControlRule{
					{
						Domains: []string{"*.example.com"},
						Policy:  config.PolicyAllow,
					},
				},
				DefaultPolicy: config.PolicyDeny,
			},
			query: &rules.Query{
				RequestedDomain: "sub.example.com",
			},
			want: true,
		},
		{
			name: "deny by wildcard domain",
			config: &config.AccessControl{
				Rules: []config.AccessControlRule{
					{
						Domains: []string{"*.example.com"},
						Policy:  config.PolicyDeny,
					},
				},
				DefaultPolicy: config.PolicyAllow,
			},
			query: &rules.Query{
				RequestedDomain: "sub.example.com",
			},
			want: false,
		},
		{
			name: "allow by domain",
			config: &config.AccessControl{
				Rules: []config.AccessControlRule{
					{
						Domains: []string{"example.org", "example.com"},
						Policy:  config.PolicyAllow,
					},
				},
				DefaultPolicy: config.PolicyDeny,
			},
			query: &rules.Query{
				RequestedDomain: "example.org",
			},
			want: true,
		},
		{
			name: "deny by domain",
			config: &config.AccessControl{
				Rules: []config.AccessControlRule{
					{
						Domains: []string{"example.org", "example.com"},
						Policy:  config.PolicyDeny,
					},
				},
				DefaultPolicy: config.PolicyAllow,
			},
			query: &rules.Query{
				RequestedDomain: "example.com",
			},
			want: false,
		},
		{
			name: "deny unknown domain",
			config: &config.AccessControl{
				Rules: []config.AccessControlRule{
					{
						Domains: []string{"example.org"},
						Policy:  config.PolicyAllow,
					},
				},
				DefaultPolicy: config.PolicyDeny,
			},
			query: &rules.Query{
				RequestedDomain: "example.com",
			},
			want: false,
		},
		{
			name: "domains are case-insensitive",
			config: &config.AccessControl{
				Rules: []config.AccessControlRule{
					{
						Domains: []string{"example.org", "example.com"},
						Policy:  config.PolicyAllow,
					},
				},
				DefaultPolicy: config.PolicyDeny,
			},
			query: &rules.Query{
				RequestedDomain: "EXAMPLE.ORG",
			},
			want: true,
		},
		{
			name: "allow by method",
			config: &config.AccessControl{
				Rules: []config.AccessControlRule{
					{
						Methods: []config.Method{"GET", "POST"},
						Policy:  config.PolicyAllow,
					},
				},
				DefaultPolicy: config.PolicyDeny,
			},
			query: &rules.Query{
				RequestedMethod: "POST",
			},
			want: true,
		},
		{
			name: "deny by method",
			config: &config.AccessControl{
				Rules: []config.AccessControlRule{
					{
						Methods: []config.Method{"GET", "POST"},
						Policy:  config.PolicyDeny,
					},
				},
				DefaultPolicy: config.PolicyAllow,
			},
			query: &rules.Query{
				RequestedMethod: "POST",
			},
			want: false,
		},
		{
			name: "deny unknown method",
			config: &config.AccessControl{
				Rules: []config.AccessControlRule{
					{
						Methods: []config.Method{"GET"},
						Policy:  config.PolicyAllow,
					},
				},
				DefaultPolicy: config.PolicyDeny,
			},
			query: &rules.Query{
				RequestedMethod: "POST",
			},
			want: false,
		},
		{
			name: "methods are case-insensitive",
			config: &config.AccessControl{
				Rules: []config.AccessControlRule{
					{
						Methods: []config.Method{"GET", "POST"},
						Policy:  config.PolicyAllow,
					},
				},
				DefaultPolicy: config.PolicyDeny,
			},
			query: &rules.Query{
				RequestedMethod: "get",
			},
			want: true,
		},
		{
			name: "allow by network",
			config: &config.AccessControl{
				Rules: []config.AccessControlRule{
					{
						Networks: []config.CIDR{
							{Prefix: netip.MustParsePrefix("10.0.0.0/8")},
							{Prefix: netip.MustParsePrefix("192.168.1.0/24")},
						},
						Policy: config.PolicyAllow,
					},
				},
				DefaultPolicy: config.PolicyDeny,
			},
			query: &rules.Query{
				SourceIP: netip.MustParseAddr("10.1.1.1"),
			},
			want: true,
		},
		{
			name: "deny by network",
			config: &config.AccessControl{
				Rules: []config.AccessControlRule{
					{
						Networks: []config.CIDR{
							{Prefix: netip.MustParsePrefix("10.0.0.0/8")},
							{Prefix: netip.MustParsePrefix("192.168.1.0/24")},
						},
						Policy: config.PolicyDeny,
					},
				},
				DefaultPolicy: config.PolicyAllow,
			},
			query: &rules.Query{
				SourceIP: netip.MustParseAddr("192.168.1.1"),
			},
			want: false,
		},
		{
			name: "allow by country",
			config: &config.AccessControl{
				Rules: []config.AccessControlRule{
					{
						Countries: []ipinfo.CountryCode{"FR", "US"},
						Policy:    config.PolicyAllow,
					},
				},
				DefaultPolicy: config.PolicyDeny,
			},
			query: &rules.Query{
				SourceCountry: "FR",
			},
			want: true,
		},
		{
			name: "deny by country",
			config: &config.AccessControl{
				Rules: []config.AccessControlRule{
					{
						Countries: []ipinfo.CountryCode{"FR", "US"},
						Policy:    config.PolicyDeny,
					},
				},
				DefaultPolicy: config.PolicyAllow,
			},
			query: &rules.Query{
				SourceCountry: "US",
			},
			want: false,
		},
		{
			name: "deny unknown country",
			config: &config.AccessControl{
				Rules: []config.AccessControlRule{
					{
						Countries: []ipinfo.CountryCode{"FR", "US"},
						Policy:    config.PolicyAllow,
					},
				},
				DefaultPolicy: config.PolicyDeny,
			},
			query: &rules.Query{
				SourceCountry: "DE",
			},
			want: false,
		},
		{
			name: "countries are case-insensitive",
			config: &config.AccessControl{
				Rules: []config.AccessControlRule{
					{
						Countries: []ipinfo.CountryCode{"FR", "US"},
						Policy:    config.PolicyAllow,
					},
				},
				DefaultPolicy: config.PolicyDeny,
			},
			query: &rules.Query{
				SourceCountry: "fr",
			},
			want: true,
		},
		{
			name: "allow by ASN",
			config: &config.AccessControl{
				Rules: []config.AccessControlRule{
					{
						AutonomousSystems: []ipinfo.ASN{1111, 2222},
						Policy:            config.PolicyAllow,
					},
				},
				DefaultPolicy: config.PolicyDeny,
			},
			query: &rules.Query{
				SourceASN: 1111,
			},
			want: true,
		},
		{
			name: "deny by ASN",
			config: &config.AccessControl{
				Rules: []config.AccessControlRule{
					{
						AutonomousSystems: []ipinfo.ASN{1111, 2222},
						Policy:            config.PolicyDeny,
					},
				},
				DefaultPolicy: config.PolicyAllow,
			},
			query: &rules.Query{
				SourceASN: 2222,
			},
			want: false,
		},
		{
			name: "deny unknown ASN",
			config: &config.AccessControl{
				Rules: []config.AccessControlRule{
					{
						AutonomousSystems: []ipinfo.ASN{1111, 2222},
						Policy:            config.PolicyAllow,
					},
				},
				DefaultPolicy: config.PolicyDeny,
			},
			query: &rules.Query{
				SourceASN: 3333,
			},
			want: false,
		},
		{
			name: "allow by domain, network, country, and ASN",
			config: &config.AccessControl{
				Rules: []config.AccessControlRule{
					{
						Domains: []string{"example.com"},
						Networks: []config.CIDR{
							{Prefix: netip.MustParsePrefix("10.0.0.0/8")},
						},
						Countries:         []ipinfo.CountryCode{"FR"},
						AutonomousSystems: []ipinfo.ASN{1111},
						Policy:            config.PolicyAllow,
					},
				},
				DefaultPolicy: config.PolicyDeny,
			},
			query: &rules.Query{
				RequestedDomain: "example.com",
				SourceIP:        netip.MustParseAddr("10.1.1.1"),
				SourceCountry:   "FR",
				SourceASN:       1111,
			},
			want: true,
		},
		{
			name: "deny by default when query doesn't fully match rule",
			config: &config.AccessControl{
				Rules: []config.AccessControlRule{
					{
						Domains: []string{"example.com"},
						Networks: []config.CIDR{
							{Prefix: netip.MustParsePrefix("10.0.0.0/8")},
						},
						Policy: config.PolicyAllow,
					},
				},
				DefaultPolicy: config.PolicyDeny,
			},
			query: &rules.Query{
				RequestedDomain: "example.com",
				SourceIP:        netip.MustParseAddr("192.168.1.1"),
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := rules.NewEngine(tt.config)
			if got := e.Authorize(tt.query).Allowed(); got != tt.want {
				t.Errorf("Engine.Authorize().Allowed() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestEngine_Authorize_EmptyRuleMatchesAll(t *testing.T) {
	// The config loader rejects rules with no conditions, but the engine keeps
	// empty-condition = match-all semantics for programmatic callers.
	e := rules.NewEngine(&config.AccessControl{
		Rules: []config.AccessControlRule{
			{Policy: config.PolicyAllow},
		},
		DefaultPolicy: config.PolicyDeny,
	})

	result := e.Authorize(&rules.Query{})
	if !result.Allowed() {
		t.Error("Engine.Authorize().Allowed() = false, want true")
	}
	if result.RuleIndex != 0 {
		t.Errorf("Engine.Authorize().RuleIndex = %v, want 0", result.RuleIndex)
	}
}

func TestAuthorizationResult_Allowed(t *testing.T) {
	tests := []struct {
		name   string
		action config.Policy
		want   bool
	}{
		{"allow", config.PolicyAllow, true},
		{"deny", config.PolicyDeny, false},
		{"unknown", "unknown", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := rules.AuthorizationResult{Action: tt.action}
			if got := r.Allowed(); got != tt.want {
				t.Errorf("Allowed() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRuleIndex_IsDefault(t *testing.T) {
	tests := []struct {
		name  string
		index rules.RuleIndex
		want  bool
	}{
		{"rule 0", 0, false},
		{"rule 5", 5, false},
		{"other negative", -2, false},
		{"default policy", rules.DefaultPolicyRuleIndex, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.index.IsDefault(); got != tt.want {
				t.Errorf("RuleIndex.IsDefault() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestEngine_Authorize_RuleIndex(t *testing.T) {
	tests := []struct {
		name   string
		config *config.AccessControl
		query  *rules.Query
		want   rules.RuleIndex
	}{
		{
			name: "second rule matches",
			config: &config.AccessControl{
				Rules: []config.AccessControlRule{
					{
						Domains: []string{"example.com"},
						Policy:  config.PolicyDeny,
					},
					{
						Domains: []string{"other.com"},
						Policy:  config.PolicyAllow,
					},
				},
				DefaultPolicy: config.PolicyDeny,
			},
			query: &rules.Query{
				RequestedDomain: "other.com",
			},
			want: 1,
		},
		{
			name: "no rule matches",
			config: &config.AccessControl{
				Rules:         []config.AccessControlRule{},
				DefaultPolicy: config.PolicyDeny,
			},
			query: &rules.Query{
				RequestedDomain: "example.com",
			},
			want: rules.DefaultPolicyRuleIndex,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := rules.NewEngine(tt.config)
			result := e.Authorize(tt.query)
			if result.RuleIndex != tt.want {
				t.Errorf("Engine.Authorize().RuleIndex = %v, want %v",
					result.RuleIndex, tt.want)
			}
			if tt.want.IsDefault() && !result.RuleIndex.IsDefault() {
				t.Errorf("Engine.Authorize().RuleIndex.IsDefault() = false, want true")
			}
		})
	}
}

func TestEngine_UpdateConfig(t *testing.T) {
	e := rules.NewEngine(&config.AccessControl{
		DefaultPolicy: config.PolicyAllow,
	})

	if got := e.Authorize(&rules.Query{}).Allowed(); got != true {
		t.Errorf("Authorize().Allowed() = %v, want %v", got, true)
	}

	e.UpdateConfig(&config.AccessControl{
		DefaultPolicy: config.PolicyDeny,
	})

	if got := e.Authorize(&rules.Query{}).Allowed(); got != false {
		t.Errorf("Authorize().Allowed() = %v, want %v", got, false)
	}
}
