package resources

import "testing"

func TestAttackRuleNameAliases(t *testing.T) {
	cases := []struct{ rule, sub, want string }{
		{"sesionVoilation", "Session Expired", "sessionv_expiry"},
		{"sessionViolation", "Session Expired", "sessionv_expiry"},
		{"HTTPProtocolAttack", "HTTP Response Splitting Attack (120) ", "crs_921120"},
		{"HTTPProtocolAttack", "HTTP Response Splitting Attack (120)", "crs_921120"},
		{"BasicAuthenticationViolation", "Possible Joomla Unauthenticated Acces", "crs_1030110"},
		{"BasicAuthenticationViolation", "Possible Joomla Unauthenticated Access", "crs_1030110"},
	}
	for _, c := range cases {
		got, err := GetSubRuleId(c.rule, c.sub)
		if err != nil || got != c.want {
			t.Errorf("GetSubRuleId(%q, %q) = %q, %v; want %q", c.rule, c.sub, got, err, c.want)
		}
	}
	if len(attackRules["sessionViolation"]) != len(attackRules["sesionVoilation"]) {
		t.Errorf("sessionViolation alias does not share sesionVoilation's subrules")
	}
}
