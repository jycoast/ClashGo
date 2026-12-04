package profile

import (
	"reflect"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestOverrideRulesPrependAndPreserveSource(t *testing.T) {
	raw := []byte("rules:\n  - MATCH,REJECT\nproxies: []\n")
	override := "+rules:\n  - IP-CIDR,172.10.10.0/24,DIRECT\n  - IP-CIDR,172.20.10.0/24,DIRECT\n  - IP-CIDR,172.16.0.0/12,DIRECT\n"
	want := []string{"IP-CIDR,172.10.10.0/24,DIRECT", "IP-CIDR,172.20.10.0/24,DIRECT", "IP-CIDR,172.16.0.0/12,DIRECT", "MATCH,REJECT"}
	for i := 0; i < 2; i++ {
		data, err := RuntimeConfigWithOverride(raw, 7890, override)
		if err != nil {
			t.Fatal(err)
		}
		var cfg map[string]any
		if err := yaml.Unmarshal(data, &cfg); err != nil {
			t.Fatal(err)
		}
		var parsed struct {
			Rules []string `yaml:"rules"`
		}
		if err := yaml.Unmarshal(data, &parsed); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(parsed.Rules, want) || cfg["+rules"] != nil {
			t.Fatal(string(data))
		}
	}
	if string(raw) != "rules:\n  - MATCH,REJECT\nproxies: []\n" {
		t.Fatal("source changed")
	}
	data, err := RuntimeConfigWithOverride(raw, 7890, "")
	if err != nil {
		t.Fatal(err)
	}
	var cleared struct {
		Rules []string `yaml:"rules"`
	}
	_ = yaml.Unmarshal(data, &cleared)
	if len(cleared.Rules) != 1 {
		t.Fatal("clearing override did not restore original rules")
	}
}

func TestInvalidOverrides(t *testing.T) {
	for _, text := range []string{"- rule", "+rules: text", "+rules: [123]", "+rules: ['']", "+rules: []\n+rules: []", "rules: []", "+rules: []\n---\n+rules: []", "+rules: ["} {
		if _, err := RuntimeConfigWithOverride([]byte("rules: []"), 7890, text); err == nil {
			t.Fatalf("accepted %q", text)
		}
	}
	for _, raw := range []string{"proxies: []", "rules: null", "base: &rules ['MATCH,DIRECT']\nrules: *rules"} {
		if _, err := RuntimeConfigWithOverride([]byte(raw), 7890, "+rules: [MATCH,DIRECT]"); err != nil {
			t.Fatal(err)
		}
	}
}
