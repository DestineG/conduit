//go:build windows

package transport

import "testing"

func TestParseNetshFirewallRuleOutputEnglishAndChinese(t *testing.T) {
	en := `
Rule Name:                            Conduit Gateway TCP 18420
----------------------------------------------------------------------
Enabled:                              Yes
Direction:                            In
Profiles:                             Domain,Private,Public
Program:                              D:\Projects\tools\conduit\gateway\conduit.exe
Action:                               Allow
`
	st := ParseNetshFirewallRuleOutput(FirewallRuleTCPName, en, `D:\Projects\tools\conduit\gateway\conduit.exe`)
	if !st.Exists || !st.Enabled || !st.PathMatches {
		t.Fatalf("expected English rule match, got %+v", st)
	}

	stale := ParseNetshFirewallRuleOutput(FirewallRuleTCPName, en, `D:\Other\conduit.exe`)
	if !stale.Exists || !stale.Enabled || stale.PathMatches {
		t.Fatalf("expected stale PathMatches=false, got %+v", stale)
	}

	zh := `
规则名称:                             Conduit Gateway UDP 18421
----------------------------------------------------------------------
已启用:                               是
方向:                                 入
配置文件:                             域,专用,公用
程序:                                 D:\Projects\tools\conduit\gateway\conduit.exe
操作:                                 允许
`
	stZh := ParseNetshFirewallRuleOutput(FirewallRuleUDPName, zh, `d:/projects/tools/conduit/gateway/conduit.exe`)
	if !stZh.Exists || !stZh.Enabled || !stZh.PathMatches {
		t.Fatalf("expected zh-CN rule match with normalized path, got %+v", stZh)
	}
}
