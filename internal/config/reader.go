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

// isPolicyField checks if the value of the given field is a valid policy.
func isPolicyField(field validator.FieldLevel) bool {
	policy, ok := reflect.TypeAssert[Policy](field.Field())
	return ok && policy.Valid()
}

// isMethodField checks if the value of the given field is an accepted HTTP method.
func isMethodField(field validator.FieldLevel) bool {
	method, ok := reflect.TypeAssert[string](field.Field())
	return ok && IsMethod(method)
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
	_ = validate.RegisterValidation("policy", isPolicyField)
	_ = validate.RegisterValidation("method", isMethodField)

	if err := validate.Struct(config); err != nil {
		return nil, err
	}

	if err := validateRules(config.AccessControl.Rules); err != nil {
		return nil, err
	}

	return &config, nil
}

// validateRules checks invariants that struct tags cannot express.
func validateRules(rules []AccessControlRule) error {
	for i, rule := range rules {
		if rule.HasConditions() {
			continue
		}
		return fmt.Errorf(
			"access_control.rules[%d]: at least one condition is required",
			i,
		)
	}
	return nil
}
