package fsvar

import (
	"maps"
	"slices"
	"strings"
	"sync"
	"unicode"
)

type variable struct{ name, value string }

type Variables struct {
	mu     sync.RWMutex
	policy *Policy
	user   map[string]variable
	system map[string]variable
}

func New(policy *Policy) *Variables { return &Variables{policy: policy} }

func (v *Variables) AddUser(raw map[string]string) error {
	names := slices.Collect(maps.Keys(raw))

	slices.Sort(names)

	batch := make(map[string]variable, len(raw))

	for _, name := range names {
		out, err := v.policy.userName(name)
		if err != nil {
			return err
		}

		if err := ValidateValue(raw[name]); err != nil {
			return &Error{name, err}
		}

		key := strings.ToLower(out)
		if _, ok := batch[key]; ok {
			return &Error{name, ErrDuplicate}
		}

		batch[key] = variable{out, raw[name]}
	}

	v.mu.Lock()
	defer v.mu.Unlock()

	if v.user == nil {
		v.user = make(map[string]variable, len(batch))
	}

	for key, val := range batch {
		v.user[key] = val
	}

	return nil
}

func (v *Variables) SetSystem(name, value string) error {
	if err := ValidateName(name); err != nil {
		return err
	}

	if err := ValidateValue(value); err != nil {
		return &Error{name, err}
	}

	v.put(name, value)

	return nil
}

type constant string

func (v *Variables) SetConst(name, value constant) error {
	if err := ValidateName(string(name)); err != nil {
		return err
	}

	if strings.IndexFunc(string(value), unicode.IsControl) >= 0 {
		return &Error{string(name), ErrValue}
	}

	v.put(string(name), string(value))

	return nil
}

func (v *Variables) put(name, value string) {
	v.mu.Lock()
	defer v.mu.Unlock()

	if v.system == nil {
		v.system = make(map[string]variable)
	}

	v.system[strings.ToLower(name)] = variable{name, value}
}

func (v *Variables) Map() map[string]string {
	v.mu.RLock()
	defer v.mu.RUnlock()

	out := make(map[string]string, len(v.user)+len(v.system))
	for key, val := range v.user {
		if _, ok := v.system[key]; !ok {
			out[val.name] = val.value
		}
	}

	for _, val := range v.system {
		out[val.name] = val.value
	}

	return out
}

func (v *Variables) DialString() (string, error) {
	m := v.Map()
	if len(m) == 0 {
		return "", nil
	}

	names := make([]string, 0, len(m))
	for name := range m {
		names = append(names, name)
	}

	slices.Sort(names)

	var b strings.Builder
	b.WriteByte('{')

	for i, name := range names {
		if err := ValidateValue(m[name]); err != nil {
			return "", &Error{name, err}
		}

		if i > 0 {
			b.WriteByte(',')
		}

		b.WriteString(name + "='" + m[name] + "'")
	}

	b.WriteByte('}')

	return b.String(), nil
}
