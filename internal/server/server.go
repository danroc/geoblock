// Package server contains the HTTP authorization server.
package server

import (
	"net/http"
	"net/netip"
	"strings"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	"github.com/danroc/geoblock/internal/ipinfo"
	"github.com/danroc/geoblock/internal/metrics"
	"github.com/danroc/geoblock/internal/rules"
)

// HTTP server timeout constants
const (
	httpTimeoutIdle  = 30 * time.Second
	httpTimeoutRead  = 10 * time.Second
	httpTimeoutWrite = 30 * time.Second
)

// HTTP headers used by reverse proxies to identify the original request.
const (
	headerForwardedFor    = "X-Forwarded-For"
	headerForwardedHost   = "X-Forwarded-Host"
	headerForwardedMethod = "X-Forwarded-Method"
)

// Fields used in the log messages
const (
	fieldRequestDomain = "request_domain"
	fieldRequestMethod = "request_method"
	fieldRequestStatus = "request_status"
	fieldSourceIP      = "source_ip"
	fieldSourceIsLocal = "source_is_local"
	fieldSourceCountry = "source_country"
	fieldSourceASN     = "source_asn"
	fieldSourceOrg     = "source_org"
)

// statusFor returns the status label for an authorization result.
func statusFor(allowed bool) metrics.Status {
	if allowed {
		return metrics.StatusAllowed
	}
	return metrics.StatusDenied
}

// localNetworkCIDRs contains the list of local network CIDRs.
var localNetworkCIDRs = []netip.Prefix{
	// IPv4
	netip.MustParsePrefix("10.0.0.0/8"),     // (RFC 1918) Class A private
	netip.MustParsePrefix("172.16.0.0/12"),  // (RFC 1918) Class B private
	netip.MustParsePrefix("192.168.0.0/16"), // (RFC 1918) Class C private
	netip.MustParsePrefix("127.0.0.0/8"),    // (RFC 1122) Loopback
	netip.MustParsePrefix("169.254.0.0/16"), // (RFC 3927) Link-local

	// IPv6
	netip.MustParsePrefix("::1/128"),   // (RFC 4291) Loopback
	netip.MustParsePrefix("fc00::/7"),  // (RFC 4193) Unique local
	netip.MustParsePrefix("fe80::/10"), // (RFC 4291) Link-local
}

// isLocalIP checks if the given IP address is a local IP address.
func isLocalIP(ip netip.Addr) bool {
	for _, cidr := range localNetworkCIDRs {
		if cidr.Contains(ip) {
			return true
		}
	}
	return false
}

// parseForwardedFor extracts the client IP from the X-Forwarded-For header.
//
// The header can contain a comma-separated list of IPs, where the first IP is typically
// the original client IP.
func parseForwardedFor(header string) string {
	ip, _, _ := strings.Cut(header, ",")
	return strings.TrimSpace(ip)
}

// logEvent returns a zerolog event based on the authorization result.
func logEvent(isAllowed bool) *zerolog.Event {
	if isAllowed {
		return log.Info()
	}
	return log.Warn()
}

// rejectInvalidRequest logs an invalid request, responds with 400, and records it.
func rejectInvalidRequest(
	w http.ResponseWriter,
	collector metrics.RequestCollector,
	start time.Time,
	domain, method, origin, reason string,
) {
	log.Error().
		Str(fieldRequestDomain, domain).
		Str(fieldRequestMethod, method).
		Str(fieldRequestStatus, metrics.StatusInvalid.String()).
		Str(fieldSourceIP, origin).
		Msg(reason)
	w.WriteHeader(http.StatusBadRequest)
	collector.RecordInvalidRequest(time.Since(start))
}

// handleForwardAuth checks if the request is authorized to access the requested
// resource. It uses the reverse proxy headers to determine the source IP and requested
// domain.
func handleForwardAuth(
	w http.ResponseWriter,
	r *http.Request,
	resolver *ipinfo.Resolver,
	engine *rules.Engine,
	collector metrics.RequestCollector,
) {
	start := time.Now()

	var (
		origin = parseForwardedFor(r.Header.Get(headerForwardedFor))
		domain = r.Header.Get(headerForwardedHost)
		method = r.Header.Get(headerForwardedMethod)
	)

	// Block the request if one or more of the required headers are missing. It probably
	// means that the request didn't come from the reverse proxy.
	if origin == "" || domain == "" || method == "" {
		rejectInvalidRequest(
			w, collector, start, domain, method, origin,
			"Missing required headers",
		)
		return
	}

	// For sanity, we check if the source IP is a valid IP address. If the IP is
	// invalid, we deny the request regardless of the default policy.
	sourceIP, err := netip.ParseAddr(origin)
	if err != nil {
		rejectInvalidRequest(
			w, collector, start, domain, method, origin,
			"Invalid source IP",
		)
		return
	}

	resolved := resolver.Resolve(sourceIP)
	result := engine.Authorize(&rules.Query{
		RequestedDomain: domain,
		RequestedMethod: method,
		SourceIP:        sourceIP,
		SourceCountry:   string(resolved.CountryCode),
		SourceASN:       uint32(resolved.ASN),
	})

	duration := time.Since(start)
	status := statusFor(result.Allowed())

	// Prepare a zerolog event for structured logging
	event := logEvent(result.Allowed()).
		Str(fieldRequestDomain, domain).
		Str(fieldRequestMethod, method).
		Str(fieldRequestStatus, status.String()).
		Str(fieldSourceIP, sourceIP.String()).
		Bool(fieldSourceIsLocal, isLocalIP(sourceIP)).
		Str(fieldSourceCountry, string(resolved.CountryCode)).
		Uint32(fieldSourceASN, uint32(resolved.ASN)).
		Str(fieldSourceOrg, resolved.Organization)

	if result.Allowed() {
		event.Msg("Request allowed")
		w.WriteHeader(http.StatusNoContent)
	} else {
		event.Msg("Request denied")
		w.WriteHeader(http.StatusForbidden)
	}

	collector.RecordRequest(metrics.RequestRecord{
		Status:    status,
		Country:   string(resolved.CountryCode),
		Method:    method,
		Duration:  duration,
		RuleIndex: result.RuleIndex,
		Action:    result.Action.String(),
	})
}

// handleHealth returns a 204 status code to indicate that the server is running.
func handleHealth(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusNoContent)
}

// New creates a new HTTP server that listens on the given address.
func New(
	address string,
	engine *rules.Engine,
	resolver *ipinfo.Resolver,
	collector metrics.RequestCollector,
	metricsHandler http.Handler,
) *http.Server {
	mux := http.NewServeMux()
	mux.HandleFunc(
		"GET /v1/forward-auth",
		func(w http.ResponseWriter, r *http.Request) {
			handleForwardAuth(w, r, resolver, engine, collector)
		},
	)
	mux.HandleFunc("GET /v1/health", handleHealth)
	mux.Handle("GET /metrics", metricsHandler)

	return &http.Server{
		Addr:         address,
		Handler:      mux,
		ReadTimeout:  httpTimeoutRead,
		WriteTimeout: httpTimeoutWrite,
		IdleTimeout:  httpTimeoutIdle,
	}
}
