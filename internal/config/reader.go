// Package config contains the schema and helper functions to work with the
// configuration file.
package config

import (
	"fmt"
	"io"
	"reflect"
	"regexp"

	"github.com/go-playground/validator/v10"
	"github.com/goccy/go-yaml"
)

// domainNameRegex matches a valid domain name as per RFC 1035. It also allows labels to
// be a single * wildcard.
var domainNameRegex = regexp.MustCompile(
	`^(\*|[a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)(\.(\*|[a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?))*$`,
)

// isDomainNameField checks if the value of the given field is a valid domain name. It
// also allows labels to be a single * wildcard.
func isDomainNameField(field validator.FieldLevel) bool {
	domain, ok := reflect.TypeAssert[string](field.Field())
	return ok && domainNameRegex.MatchString(domain)
}

// ReadConfig reads the configuration from the given reader and returns it.
func ReadConfig(reader io.Reader) (*Configuration, error) {
	data, err := io.ReadAll(reader)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}

	var config Configuration
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	validate := validator.New()
	_ = validate.RegisterValidation("domain", isDomainNameField)

	if err := validate.Struct(config); err != nil {
		return nil, err
	}

	return &config, nil
}
