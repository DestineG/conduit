import 'package:conduit_mobile/gen/proto/conduit/v3/account.pb.dart';
import 'package:conduit_mobile/gen/proto/conduit/v3/control.pb.dart';
import 'package:conduit_mobile/features/accounts/account_presentation.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  test('known GPT models never default to the complementary quota group', () {
    for (final combined in ['Claude & GPT', '第三方模型（Claude）']) {
      expect(
        quotaGroupForModel(['Gemini', combined], 'gpt-5', knownModel: true),
        isNull,
      );
    }
  });

  final host = AccountRow(
    agentId: 'antigravity',
    kind: AccountKind.ACCOUNT_KIND_HOST_MANAGED,
    label: '默认账号',
  );
  final work = AccountRow(
    agentId: 'codex',
    label: ' Default ',
    identityHint: ' me@example.com ',
  );
  test('placeholder and fallback order', () {
    for (final s in [
      ' ',
      '默认账号',
      ' 桌面端账号 ',
      'dEfault',
      'HOST_MANAGED',
      '未命名账号',
    ]) {
      expect(isPlaceholderAccountLabel(s), isTrue);
    }
    expect(accountTitle(host), '');
    expect(accountEffectiveTitle(host, sameAgentCount: 1), 'Antigravity');
    expect(accountTitle(work), 'me@example.com');
    expect(
      accountTitle(AccountRow(label: ' Team ', identityHint: 'mail')),
      'Team',
    );
    expect(accountTitle(AccountRow()), '本机登录');
    final api = AccountRow(kind: AccountKind.ACCOUNT_KIND_API_KEY);
    expect(accountTitle(api), 'API Key');
    api.baseUrl = 'https://example.org:888/v1';
    expect(accountTitle(api), 'example.org');
    api.baseUrl = '//relay.example.com/v1';
    expect(accountTitle(api), 'relay.example.com');
    expect(
      accountScopedTitle(work, sameAgentCount: 2, agentName: ' Custom '),
      'Custom · me@example.com',
    );
    expect(isAccountSwitchEligible(host), isFalse);
    expect(
      agentDisplayName(
        'codex',
        agents: [AgentInfo(agentId: 'codex', displayName: 'Custom')],
      ),
      'Custom',
    );
  });
  test('scope counts slots per agent', () {
    final list = [host, work];
    for (final a in list) {
      expect(isMultiSlotAgent(a.agentId, list), isFalse);
    }
    list.add(AccountRow(agentId: 'codex'));
    expect(isMultiSlotAgent('codex', list), isTrue);
    expect(isMultiSlotAgent('antigravity', list), isFalse);
    expect(isMultiSlotAgent('antigravity', [host, host]), isFalse);
    expect(accountScopedTitle(host, sameAgentCount: 2), 'Antigravity');
    expect(accountScopedTitle(work, sameAgentCount: 1), 'Codex');
    expect(
      accountScopedTitle(work, sameAgentCount: 2),
      'Codex · me@example.com',
    );
  });
  test('eligibility and official quota health', () {
    for (final state in [
      AccountState.ACCOUNT_STATE_QUOTA_EXHAUSTED,
      AccountState.ACCOUNT_STATE_DISABLED,
      AccountState.ACCOUNT_STATE_EXPIRED,
      AccountState.ACCOUNT_STATE_ERROR,
      AccountState.ACCOUNT_STATE_LOGGING_IN,
      AccountState.ACCOUNT_STATE_LOGGED_OUT,
    ]) {
      expect(isAccountSwitchEligible(AccountRow(state: state)), isFalse);
    }
    final a = AccountRow(state: AccountState.ACCOUNT_STATE_READY);
    expect(isAccountSwitchEligible(a), isTrue);
    expect(accountHealthTone(a), AccountHealthTone.unknown);
    a.quotaWindows.add(
      QuotaWindow(windowId: '5h', hasOfficialQuota: true, remainingPercent: 80),
    );
    expect(accountQuotaHint(a), '5h 剩余 80%');
    expect(accountHealthTone(a), AccountHealthTone.healthy);
    a.quotaWindows.first.remainingPercent = 15;
    expect(accountHealthTone(a), AccountHealthTone.caution);
    a.quotaWindows.first.remainingPercent = 0;
    expect(accountHealthTone(a), AccountHealthTone.critical);
  });

  test('official zero survives omitted proto3 percentages', () {
    QuotaWindow exhausted(String group) {
      final window = QuotaWindow(
        groupLabel: group,
        hasOfficialQuota: true,
        remainingPercent: 0.0,
      );
      // Dart retains explicit defaults. Match Go's implicit scalar encoding.
      window.clearRemainingPercent();
      final decoded = QuotaWindow.fromBuffer(window.writeToBuffer());
      expect(decoded.hasRemainingPercent(), isFalse);
      expect(decoded.remainingPercent, 0.0);
      return decoded;
    }

    final a = AccountRow(
      quotaWindows: [
        exhausted('A'),
        QuotaWindow(
          groupLabel: 'B',
          hasOfficialQuota: true,
          remainingPercent: 80,
        ),
      ],
    );
    expect(accountHealthTone(a), AccountHealthTone.critical);
    expect(accountQuotaHint(a), '部分模型组受限');
    a.quotaWindows[1] = exhausted('B');
    expect(accountHealthTone(a), AccountHealthTone.critical);
    expect(accountQuotaHint(a), '额度已耗尽');
  });

  test('tightest official window and independent groups', () {
    final short = QuotaWindow(
      windowId: '5h',
      hasOfficialQuota: true,
      remainingPercent: 60,
    );
    final long = QuotaWindow(
      windowId: 'secondary',
      hasOfficialQuota: true,
      remainingPercent: 0,
    );
    final a = AccountRow(
      quotaWindows: [short, long, QuotaWindow(hasOfficialQuota: false)],
    );
    expect(accountHealthTone(a), AccountHealthTone.critical);
    expect(accountQuotaHint(a), '额度已耗尽');
    short.groupLabel = 'A';
    long.groupLabel = 'B';
    expect(accountQuotaHint(a), '部分模型组受限');
    long.remainingPercent = 10;
    expect(accountQuotaHint(a), '7d 剩余 10%');
    expect(accountHealthTone(a), AccountHealthTone.caution);
    long.remainingPercent = 16;
    expect(accountHealthTone(a), AccountHealthTone.healthy);
    long.stale = true;
    expect(accountQuotaHint(a), '5h 剩余 60%');
  });
}
