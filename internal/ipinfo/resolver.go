// Package ipinfo provides an IP resolver that returns information about an IP address.
package ipinfo

import (
	"context"
	"errors"
	"net/netip"
	"sync/atomic"
	"time"

	"github.com/danroc/geoblock/internal/itree"
)

// ResTree is a type alias for an interval tree that maps IP addresses to resolutions.
type ResTree = itree.Tree[netip.Addr, Resolution]

// CountryCode is an ISO 3166-1 alpha-2 country code.
type CountryCode string

// ASN is an Autonomous System Number.
type ASN uint32

// UnknownASN is the ASN reported for addresses with no ASN information.
const UnknownASN ASN = 0

// Resolution contains the result of resolving an IP address.
type Resolution struct {
	CountryCode  CountryCode // ISO 3166-1 alpha-2 country code
	Organization string      // Organization name
	ASN          ASN         // Autonomous System Number, UnknownASN if unknown
}

// mergeResolutions combines multiple Resolution objects by taking the last non-zero
// value for each field. This implements a "last-write-wins" strategy where later
// resolutions override earlier ones.
func mergeResolutions(resolutions []Resolution) Resolution {
	var merged Resolution
	for _, r := range resolutions {
		if r.CountryCode != "" {
			merged.CountryCode = r.CountryCode
		}
		if r.Organization != "" {
			merged.Organization = r.Organization
		}
		if r.ASN != UnknownASN {
			merged.ASN = r.ASN
		}
	}
	return merged
}

// DBUpdateCollector collects metrics for database updates.
type DBUpdateCollector interface {
	RecordDBUpdate(entries map[DBSource]uint64, duration time.Duration)
}

// DBSource identifies one of the IP databases loaded by the resolver.
type DBSource uint8

// Database sources loaded by the resolver.
const (
	UnknownDBSource DBSource = iota
	DBCountryIPv4
	DBCountryIPv6
	DBASNIPv4
	DBASNIPv6
)

// Labels returns the database and IP-version metric label values.
func (s DBSource) Labels() (database, ipVersion string) {
	switch s {
	case DBCountryIPv4:
		return "country", "4"
	case DBCountryIPv6:
		return "country", "6"
	case DBASNIPv4:
		return "asn", "4"
	case DBASNIPv6:
		return "asn", "6"
	default:
		return "unknown", "unknown"
	}
}

// DBSourceSpec defines a database source with its URL and parser.
type DBSourceSpec struct {
	Source DBSource
	URL    string
	Parser ParserFunc
}

// defaultSources returns the database sources to fetch during updates.
func defaultSources() []DBSourceSpec {
	return []DBSourceSpec{
		// Country databases
		{
			Source: DBCountryIPv4,
			URL:    CountryIPv4URL,
			Parser: ParseCountryRecord,
		},
		{
			Source: DBCountryIPv6,
			URL:    CountryIPv6URL,
			Parser: ParseCountryRecord,
		},

		// ASN databases
		{
			Source: DBASNIPv4,
			URL:    ASNIPv4URL,
			Parser: ParseASNRecord,
		},
		{
			Source: DBASNIPv6,
			URL:    ASNIPv6URL,
			Parser: ParseASNRecord,
		},
	}
}

// Resolver is an IP resolver that returns information about an IP address.
type Resolver struct {
	db        atomic.Pointer[ResTree]
	collector DBUpdateCollector
	fetcher   Fetcher
}

// NewResolver creates a new IP resolver with the given metrics collector
// and fetcher. The resolver starts with an empty database, so it is safe to use
// before the first successful [Resolver.Update].
func NewResolver(
	collector DBUpdateCollector,
	fetcher Fetcher,
) *Resolver {
	r := &Resolver{
		collector: collector,
		fetcher:   fetcher,
	}
	r.db.Store(itree.NewTree[netip.Addr, Resolution]())
	return r
}

// Update updates the databases used by the resolver. The context can be used to cancel
// the update operation.
//
// If an error occurs while updating a database, the function proceeds to update the
// next database and returns all the errors at the end.
func (r *Resolver) Update(ctx context.Context) error {
	start := time.Now()
	db := itree.NewTree[netip.Addr, Resolution]()
	loader := NewLoader(r.fetcher)

	var errs []error
	entries := make(map[DBSource]uint64)
	for _, src := range defaultSources() {
		count, err := loader.Load(ctx, db, src)
		if err != nil {
			errs = append(errs, err)
		}
		entries[src.Source] = count
	}

	if len(errs) > 0 {
		return errors.Join(errs...)
	}

	// Combine identical intervals into single entries.
	r.db.Store(db.Compacted(mergeResolutions))
	r.collector.RecordDBUpdate(entries, time.Since(start))
	return nil
}

// Resolve resolves the given IP address to a country code and an ASN.
//
// It is the caller's responsibility to check if the IP is valid.
//
// Before the first successful [Resolver.Update], the resolver uses an empty
// database, so Resolve returns the zero Resolution instead of panicking. If the
// country of the IP is not found, the CountryCode field of the result will be an
// empty string. If the ASN of the IP is not found, the ASN field of the result
// will be UnknownASN.
//
// The Organization field is present for informational purposes only. It is not used by
// the rules engine.
func (r *Resolver) Resolve(ip netip.Addr) Resolution {
	return mergeResolutions(r.db.Load().Query(ip))
}
