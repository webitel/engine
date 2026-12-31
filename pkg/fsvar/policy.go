package fsvar

import "strings"

const UserPrefix = "usr_"

type Policy struct {
	allowed map[string]string
}

func NewPolicy(allowed ...string) (*Policy, error) {
	p := &Policy{allowed: make(map[string]string, len(allowed))}
	for _, name := range allowed {
		if err := ValidateName(name); err != nil {
			return nil, err
		}

		if isReserved(name) {
			return nil, &Error{name, ErrReserved}
		}

		p.allowed[strings.ToLower(name)] = name
	}

	return p, nil
}

func (p *Policy) userName(name string) (string, error) {
	if err := ValidateName(name); err != nil {
		return "", err
	}

	lower := strings.ToLower(name)
	if p != nil {
		if canonical, ok := p.allowed[lower]; ok {
			return canonical, nil
		}
	}

	rest := name
	if strings.HasPrefix(lower, UserPrefix) {
		rest = name[len(UserPrefix):]
	}

	out := UserPrefix + rest
	if rest == "" {
		return "", &Error{name, ErrName}
	}

	return out, nil
}

func isReserved(name string) bool {
	n := strings.ToLower(name)
	if strings.Contains(n, "exec") || strings.Contains(n, "_hook") {
		return true
	}

	for _, p := range []string{
		"api_", "sip_", "wbt_", "webitel_", "cc_", "origination_",
		"originate_", "effective_", "bridge_", "session_", "domain_",
	} {
		if strings.HasPrefix(n, p) {
			return true
		}
	}

	return false
}
