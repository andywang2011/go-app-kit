package middleware

import (
	"errors"
	"fmt"
	"net"
	"net/netip"
	"strings"

	"github.com/andywang2011/go-app-kit/core"
	"github.com/andywang2011/go-app-kit/errcode"
	"github.com/andywang2011/go-logging"

	"github.com/gin-gonic/gin"
)

// ErrAccessWhitelistConfig is returned (wrapped) by NewAccessWhitelist when the
// configuration is unusable, so the process fails at start instead of silently
// running with a whitelist that does not match what the operator wrote.
var ErrAccessWhitelistConfig = errors.New("access whitelist: invalid config")

// AccessWhitelistConfig configures the client IP whitelist. It is a kit-owned
// struct so the middleware never imports a caller's wire/config.
type AccessWhitelistConfig struct {
	// Enabled turns the whitelist on. When true the list is enforced in every
	// environment, production included. When false nothing is blocked.
	Enabled bool
	// Required makes a disabled whitelist a startup error. Customer projects
	// that must never run without one set it true.
	Required bool
	// CIDRs is the set of allowed clients. Each entry is a CIDR ("10.0.0.0/8",
	// "2001:db8::/32") or a single IP ("192.0.2.7", treated as /32 or /128).
	CIDRs []string
}

// AccessWhitelist restricts access by client IP.
//
// The client IP comes from gin's Context.ClientIP, which honors forwarded
// headers only for proxies listed in the engine's TrustedProxies. Callers behind
// a reverse proxy must configure gin.Engine.SetTrustedProxies accordingly;
// otherwise forged X-Forwarded-For headers cannot influence the result.
type AccessWhitelist struct {
	env      string
	enabled  bool
	prefixes []netip.Prefix
}

// NewAccessWhitelist creates IP whitelist middleware from the given env and
// config. It returns ErrAccessWhitelistConfig when an entry is not a valid IP or
// CIDR, when Enabled has an empty list (it would lock everybody out), or when
// Required is set but Enabled is not. A disabled whitelist is logged once.
func NewAccessWhitelist(env string, cfg AccessWhitelistConfig) (*AccessWhitelist, error) {
	if cfg.Required && !cfg.Enabled {
		return nil, fmt.Errorf("%w: access_whitelist.required is set but access_whitelist.enabled is false", ErrAccessWhitelistConfig)
	}
	prefixes := make([]netip.Prefix, 0, len(cfg.CIDRs))
	for _, raw := range cfg.CIDRs {
		p, err := parseWhitelistEntry(raw)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrAccessWhitelistConfig, err)
		}
		prefixes = append(prefixes, p)
	}
	if cfg.Enabled && len(prefixes) == 0 {
		return nil, fmt.Errorf("%w: access_whitelist.enabled is true but ip_list is empty", ErrAccessWhitelistConfig)
	}
	if !cfg.Enabled && logging.IsSetup {
		logging.New().Warn("access whitelist is disabled; every client IP is accepted", env, nil)
	}
	return &AccessWhitelist{env: env, enabled: cfg.Enabled, prefixes: prefixes}, nil
}

// parseWhitelistEntry accepts "ip" or "ip/len" and returns a masked prefix.
func parseWhitelistEntry(raw string) (netip.Prefix, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return netip.Prefix{}, errors.New("empty entry")
	}
	if !strings.Contains(s, "/") {
		addr, err := netip.ParseAddr(s)
		if err != nil {
			return netip.Prefix{}, fmt.Errorf("invalid IP %q", raw)
		}
		addr = addr.Unmap()
		return netip.PrefixFrom(addr, addr.BitLen()), nil
	}
	if _, _, err := net.ParseCIDR(s); err != nil {
		return netip.Prefix{}, fmt.Errorf("invalid CIDR %q", raw)
	}
	p, err := netip.ParsePrefix(s)
	if err != nil {
		return netip.Prefix{}, fmt.Errorf("invalid CIDR %q", raw)
	}
	return p.Masked(), nil
}

// Enabled reports whether the whitelist is enforced.
func (m *AccessWhitelist) Enabled() bool { return m != nil && m.enabled }

func (m *AccessWhitelist) allows(ip string) bool {
	addr, err := netip.ParseAddr(ip)
	if err != nil {
		return false
	}
	addr = addr.Unmap()
	for _, p := range m.prefixes {
		if p.Contains(addr) {
			return true
		}
	}
	return false
}

// Handle is the kit handler enforcing the whitelist.
func (m *AccessWhitelist) Handle(c *core.Context) {
	if !m.enabled {
		c.Next()
		return
	}

	userIP := c.ClientIP()
	if userIP != "" && m.allows(userIP) {
		c.Next()
		return
	}

	c.FailWithErrCode(errcode.LibNotInWhitelist, gin.H{
		"ip":      userIP,
		"enabled": m.enabled,
	})
	c.Abort()
}
