// Package o11y contains shared configuration for Dune's telemetry.
package o11y

import (
	"errors"
	"net/url"
	"strings"
)

// Endpoint builds a signal URL from an OTLP HTTP base URL.
func Endpoint(base, signal string) (string, error) {
	u, err := url.Parse(base)
	if err != nil || u == nil || (u.Scheme != "http" && u.Scheme != "https") ||
		u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", errors.New("OTLP endpoint must be an HTTP URL without credentials, query or fragment")
	}
	return strings.TrimRight(base, "/") + "/v1/" + signal, nil
}
