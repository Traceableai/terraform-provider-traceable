package resources

import (
	"os"
	"strings"
	"testing"
)

// The supported rule and subrule names in the waap_config docs are written by
// hand, so check they list every name the provider accepts.
func TestWaapConfigDocsListEveryRuleName(t *testing.T) {
	b, err := os.ReadFile("../../templates/resources/waap_config.md.tmpl")
	if err != nil {
		t.Fatal(err)
	}
	doc := string(b)
	for rule, subrules := range attackRules {
		if !strings.Contains(doc, "`"+rule+"`") {
			t.Errorf("rule_name %q is not documented", rule)
		}
		for sub := range subrules {
			if !strings.Contains(doc, "`"+sub+"`") {
				t.Errorf("subrule %q of %q is not documented", sub, rule)
			}
		}
	}
}
