// Package rules contains all rules related logic.
package rules

import (
	"net/netip"
	"slices"
	"strings"
	"sync/atomic"

	"github.com/danroc/geoblock/internal/config"
	"github.com/danroc/geoblock/internal/glob"
	"github.com/danroc/geoblock/internal/ipinfo"
)

// RuleIndex identifies the access control rule that decided a request, or the
// default policy when no rule matched.
type RuleIndex int

// DefaultPolicyRuleIndex is the rule index used when no rule matched and the
// default policy was applied.
const DefaultPolicyRuleIndex RuleIndex = -1

// IsDefault reports whether the default policy decided the request.
func (i RuleIndex) IsDefault() bool { return i == DefaultPolicyRuleIndex }

// Engine is the access control engine that checks if a given query is allowed by the
// rules.
type Engine struct {
	config atomic.Pointer[config.AccessControl]
}

// NewEngine creates a new access control engine for the given access control
// configuration.
func NewEngine(cfg *config.AccessControl) *Engine {
	e := &Engine{}
	e.config.Store(cfg)
	return e
}

// Query represents a query to be checked by the access control engine.
type Query struct {
	RequestedDomain string
	RequestedMethod string
	SourceIP        netip.Addr
	SourceCountry   ipinfo.CountryCode
	SourceASN       ipinfo.ASN
}

// match checks if any of the conditions match the given matchFunc. If the conditions
// slice is empty, it returns true (match all).
func match[T any](conditions []T, matchFunc func(T) bool) bool {
	if slices.ContainsFunc(conditions, matchFunc) {
		return true
	}
	return len(conditions) == 0
}

// ruleApplies checks if the given query is allowed or denied by the given rule. For a
// rule to be applicable, the query must match all of the rule's conditions.
//
// Empty conditions are considered as "match all". For example, if a rule has no
// domains, it will match all domains.
//
// Domains, methods and countries are case-insensitive.
func ruleApplies(
	rule *config.AccessControlRule,
	query *Query,
) bool {
	if !match(rule.Domains, func(domain string) bool {
		return glob.MatchFold(domain, query.RequestedDomain)
	}) {
		return false
	}

	if !match(rule.Methods, func(method config.Method) bool {
		return strings.EqualFold(method.String(), query.RequestedMethod)
	}) {
		return false
	}

	if !match(rule.Networks, func(network config.CIDR) bool {
		return network.Contains(query.SourceIP)
	}) {
		return false
	}

	if !match(rule.Countries, func(country ipinfo.CountryCode) bool {
		return strings.EqualFold(string(country), string(query.SourceCountry))
	}) {
		return false
	}

	if !match(rule.AutonomousSystems, func(asn ipinfo.ASN) bool {
		return asn == query.SourceASN
	}) {
		return false
	}

	return true
}

// UpdateConfig updates the engine's configuration with the given access control
// configuration.
func (e *Engine) UpdateConfig(cfg *config.AccessControl) {
	e.config.Store(cfg)
}

// AuthorizationResult contains the result of an authorization check with metadata.
// RuleIndex is DefaultPolicyRuleIndex if the default policy was used and Action is the
// applied policy.
type AuthorizationResult struct {
	RuleIndex RuleIndex
	Action    config.Policy
}

// Allowed reports whether the result permits access.
func (r AuthorizationResult) Allowed() bool {
	return r.Action == config.PolicyAllow
}

// Authorize checks if the given query is allowed by the engine's rules and returns
// detailed result including which rule matched.
func (e *Engine) Authorize(query *Query) AuthorizationResult {
	// Loop through all rules and apply the first matching rule.
	cfg := e.config.Load()
	for i := range cfg.Rules {
		rule := &cfg.Rules[i]
		if ruleApplies(rule, query) {
			return AuthorizationResult{
				RuleIndex: RuleIndex(i),
				Action:    rule.Policy,
			}
		}
	}

	// No rule matched, apply default policy.
	return AuthorizationResult{
		RuleIndex: DefaultPolicyRuleIndex,
		Action:    cfg.DefaultPolicy,
	}
}
