package fsvar

import (
	"errors"
	"strings"
	"testing"
)

func TestUserCannotOverrideSystem(t *testing.T) {
	v := New(nil)
	if err := v.SetSystem("sip_h_X-Webitel-Domain-Id", "1"); err != nil {
		t.Fatal(err)
	}

	err := v.AddUser(map[string]string{"SIP_H_x-webitel-domain-id": "2", "api_on_answer": "system id"})
	if err != nil {
		t.Fatal(err)
	}

	m := v.Map()
	if m["sip_h_X-Webitel-Domain-Id"] != "1" || m["api_on_answer"] != "" || m["usr_api_on_answer"] != "system id" {
		t.Fatalf("unexpected: %v", m)
	}
}

func TestInjectionRejected(t *testing.T) {
	for _, s := range []string{
		"a',api_on_answer='system id", "a,b=c", "1}sofia/x", "[x=1]", "a|b", "a:_:b",
		"${system id}", "$${domain}", "^^:a:b", "a\nbgapi status", "a\\'", "x;y=1", "ARRAY::a", "\xff",
	} {
		v := New(nil)
		if err := v.AddUser(map[string]string{"ok": "1", "x": s}); !errors.Is(err, ErrValue) {
			t.Errorf("%q: got %v", s, err)
		}

		if len(v.Map()) != 0 {
			t.Errorf("%q: not atomic", s)
		}

		if v.SetSystem("cc_member_name", s) == nil {
			t.Errorf("%q: accepted as system value", s)
		}
	}
}

func TestNames(t *testing.T) {
	p, err := NewPolicy("Customer_Id")
	if err != nil {
		t.Fatal(err)
	}

	v := New(p)
	if err := v.AddUser(map[string]string{"customer_id": "7", "usr_a": "1"}); err != nil {
		t.Fatal(err)
	}

	if m := v.Map(); m["Customer_Id"] != "7" || m["usr_a"] != "1" || len(m) != 2 {
		t.Fatalf("unexpected: %v", m)
	}

	if err := v.AddUser(map[string]string{"a": "1", "usr_A": "2"}); !errors.Is(err, ErrDuplicate) {
		t.Fatal(err)
	}

	for _, n := range []string{"", "a=b", "a,b", "usr_", "a b"} {
		if v.AddUser(map[string]string{n: "1"}) == nil {
			t.Errorf("name %q accepted", n)
		}
	}

	for _, n := range []string{"execute_on_answer", "API_HANGUP_HOOK", "sip_h_X", "wbt_from_id", "record_post_process_exec_api"} {
		if _, err := NewPolicy(n); !errors.Is(err, ErrReserved) {
			t.Errorf("%q allowed: %v", n, err)
		}
	}
}

func TestDialStringAndConst(t *testing.T) {
	var v Variables
	if s, _ := v.DialString(); s != "" {
		t.Fatal(s)
	}

	_ = v.SetSystem("b", "John Doe")

	_ = v.AddUser(map[string]string{"a": ""})
	if s, err := v.DialString(); err != nil || s != "{b='John Doe',usr_a=''}" {
		t.Fatal(s, err)
	}

	if err := v.SetConst("absolute_codec_string", "PCMA,PCMU"); err != nil {
		t.Fatal(err)
	}

	if _, err := v.DialString(); !errors.Is(err, ErrValue) {
		t.Fatal(err)
	}
}

func TestDestinationAndSanitize(t *testing.T) {
	for _, s := range []string{"+380501234567", "*72#", "john.doe@example.com"} {
		if ValidateDestination(s) != nil {
			t.Errorf("rejected %q", s)
		}
	}

	for _, s := range []string{"", "100,200", "100|200", "a/b", "1 2", "100:_:200"} {
		if ValidateDestination(s) == nil {
			t.Errorf("accepted %q", s)
		}
	}

	if got := SanitizeName("Мар'яна, [VIP]"); got != "Марʼяна   VIP " {
		t.Errorf("%q", got)
	}
}

func FuzzSanitizeName(f *testing.F) {
	f.Add("ARRAY:::_:_:'")
	f.Fuzz(func(t *testing.T, s string) {
		if err := ValidateValue(SanitizeName(s)); err != nil {
			t.Fatalf("%q: %v", s, err)
		}
	})
}

func FuzzAddUser(f *testing.F) {
	f.Add("a", "b")
	f.Add("x='1',api_on_answer", "${system id}")
	f.Fuzz(func(t *testing.T, name, value string) {
		v := New(nil)

		_ = v.SetSystem("wbt_from_id", "1")
		if v.AddUser(map[string]string{name: value}) != nil {
			return
		}

		m := v.Map()
		if len(m) != 2 || m["wbt_from_id"] != "1" {
			t.Fatalf("override: %v", m)
		}

		s, err := v.DialString()
		if err != nil || strings.Count(s, "'") != 4 || strings.Count(s, ",") != 1 || strings.Count(s, "}") != 1 {
			t.Fatalf("broken block %q %v", s, err)
		}
	})
}
