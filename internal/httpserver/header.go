package httpserver

import (
	"net/textproto"
	"strings"
)

// Header stores HTTP fields case-insensitively while preserving repeated values.
type Header map[string][]string

func (h Header) Add(name string, value string) {
	key := canonicalHeaderName(name)
	h[key] = append(h[key], value)
}

func (h Header) Set(name string, value string) {
	h[canonicalHeaderName(name)] = []string{value}
}

func (h Header) Get(name string) string {
	values := h.Values(name)
	if len(values) == 0 {
		return ""
	}
	return values[0]
}

func (h Header) Values(name string) []string {
	values := h[canonicalHeaderName(name)]
	out := make([]string, len(values))
	copy(out, values)
	return out
}

func (h Header) Has(name string) bool {
	_, ok := h[canonicalHeaderName(name)]
	return ok
}

func canonicalHeaderName(name string) string {
	return textproto.CanonicalMIMEHeaderKey(strings.TrimSpace(name))
}
