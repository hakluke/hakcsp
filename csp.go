package main

import (
	"html"
	"net/http"
	"regexp"
	"strings"
)

var (
	metaTagRe     = regexp.MustCompile(`(?is)<meta\b(?:[^>"']|"[^"]*"|'[^']*')*>`)
	attrRe        = regexp.MustCompile(`(?i)([^\s=/>]+)(?:\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s>]+)))?`)
	hostnameLabel = regexp.MustCompile(`^[a-z0-9_](?:[a-z0-9_-]{0,61}[a-z0-9_])?$`)
)

var cspHeaderNames = []string{
	"Content-Security-Policy",
	"Content-Security-Policy-Report-Only",
}

func domainsFromHeaders(h http.Header) []string {
	var domains []string
	for _, name := range cspHeaderNames {
		for _, value := range h.Values(name) {
			domains = append(domains, domainsFromCSP(value)...)
		}
	}
	return domains
}

func domainsFromHTML(page string) []string {
	var domains []string
	for _, tag := range metaTagRe.FindAllString(page, -1) {
		attrs := parseHTMLAttrs(tag)
		if !strings.EqualFold(strings.TrimSpace(attrs["http-equiv"]), "Content-Security-Policy") {
			continue
		}
		domains = append(domains, domainsFromCSP(html.UnescapeString(attrs["content"]))...)
	}
	return domains
}

func parseHTMLAttrs(tag string) map[string]string {
	attrs := make(map[string]string)
	inner := tag
	if i := strings.Index(strings.ToLower(tag), "meta"); i >= 0 {
		inner = tag[i+4:]
	}
	inner = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(inner), ">"))
	inner = strings.TrimSuffix(inner, "/")
	for _, match := range attrRe.FindAllStringSubmatch(inner, -1) {
		name := strings.ToLower(match[1])
		value := match[2]
		if value == "" {
			value = match[3]
		}
		if value == "" {
			value = match[4]
		}
		attrs[name] = value
	}
	return attrs
}

func domainsFromCSP(policy string) []string {
	var domains []string
	fields := strings.FieldsFunc(policy, func(r rune) bool {
		return r == ';' || r == ',' || r == ' ' || r == '\t' || r == '\n' || r == '\r'
	})
	for _, field := range fields {
		if domain := domainFromCSPToken(field); domain != "" {
			domains = append(domains, domain)
		}
	}
	return domains
}

func domainFromCSPToken(token string) string {
	token = strings.TrimSpace(token)
	token = strings.Trim(token, `"'`)
	if token == "" {
		return ""
	}

	lower := strings.ToLower(token)
	switch lower {
	case "self", "none", "unsafe-inline", "unsafe-eval", "strict-dynamic",
		"unsafe-hashes", "report-sample", "unsafe-allow-redirects",
		"wasm-unsafe-eval", "inline-speculation-rules":
		return ""
	}
	if strings.HasPrefix(lower, "nonce-") ||
		strings.HasPrefix(lower, "sha256-") ||
		strings.HasPrefix(lower, "sha384-") ||
		strings.HasPrefix(lower, "sha512-") {
		return ""
	}

	if i := strings.Index(lower, "://"); i >= 0 {
		lower = lower[i+3:]
	} else if strings.HasSuffix(lower, ":") && !strings.Contains(lower, ".") {
		return ""
	}

	if i := strings.IndexAny(lower, "/?#"); i >= 0 {
		lower = lower[:i]
	}
	if i := strings.LastIndex(lower, "@"); i >= 0 {
		lower = lower[i+1:]
	}
	if strings.HasPrefix(lower, "[") {
		return ""
	}
	if i := strings.LastIndex(lower, ":"); i >= 0 && isAllDigits(lower[i+1:]) {
		lower = lower[:i]
	}

	lower = strings.TrimPrefix(lower, "*.")
	lower = strings.TrimSuffix(lower, ".")
	if !isDomain(lower) {
		return ""
	}
	return lower
}

func isDomain(s string) bool {
	if s == "" || len(s) > 253 || !strings.Contains(s, ".") {
		return false
	}
	labels := strings.Split(s, ".")
	if len(labels) < 2 {
		return false
	}
	for _, label := range labels {
		if !hostnameLabel.MatchString(label) {
			return false
		}
	}
	return true
}

func isAllDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
