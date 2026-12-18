import '../../gen/proto/conduit/v3/account.pb.dart';

import '../../gen/proto/conduit/v3/session.pb.dart';
import '../../gen/proto/conduit/v3/control.pb.dart';

typedef AgentInfo = AgentRow;
bool isPlaceholderAccountLabel(String label) => const {
  '',
  '默认账号',
  '桌面端账号',
  'default',
  'host_managed',
  '未命名账号',
}.contains(label.trim().toLowerCase());
String agentDisplayName(
  String agentId, {
  Iterable<AgentInfo> agents = const [],
}) {
  for (final a in agents) {
    if (a.agentId == agentId && a.displayName.trim().isNotEmpty) {
      return a.displayName.trim();
    }
  }
  return const {'codex': 'Codex', 'antigravity': 'Antigravity'}[agentId] ??
      agentId;
}

String accountTitle(AccountRow a) {
  if (!isPlaceholderAccountLabel(a.label)) return a.label.trim();
  if (a.identityHint.trim().isNotEmpty) return a.identityHint.trim();
  if (a.kind == AccountKind.ACCOUNT_KIND_HOST_MANAGED) return '';
  if (a.kind != AccountKind.ACCOUNT_KIND_API_KEY) return '本机登录';
  final url = a.baseUrl.trim();
  final host =
      Uri.tryParse(url.contains('://') ? url : 'https://$url')?.host ?? '';
  return host.isEmpty ? 'API Key' : host;
}

String accountEffectiveTitle(
  AccountRow a, {
  required int sameAgentCount,
  String? agentName,
}) {
  final dn = accountTitle(a);
  return dn.isEmpty ? agentName ?? agentDisplayName(a.agentId) : dn;
}

String accountScopedTitle(
  AccountRow a, {
  required int sameAgentCount,
  String? agentName,
}) {
  final ag = (agentName ?? agentDisplayName(a.agentId)).trim();
  if (sameAgentCount <= 1 || a.kind == AccountKind.ACCOUNT_KIND_HOST_MANAGED) {
    return ag;
  }
  final dn = accountTitle(a);
  return dn.isEmpty ? ag : '$ag · $dn';
}

bool isMultiSlotAgent(String agentId, Iterable<AccountRow> allAccounts) {
  final list = allAccounts.where((a) => a.agentId == agentId).toList();
  return list.length >= 2 &&
      list.any((a) => a.kind != AccountKind.ACCOUNT_KIND_HOST_MANAGED);
}

const _blocked = {
  AccountState.ACCOUNT_STATE_DISABLED: '已停用',
  AccountState.ACCOUNT_STATE_LOGGED_OUT: '未登录',
  AccountState.ACCOUNT_STATE_EXPIRED: '凭证过期',
  AccountState.ACCOUNT_STATE_ERROR: '异常',
  AccountState.ACCOUNT_STATE_LOGGING_IN: '登录中',
};
bool isAccountSwitchEligible(AccountRow a) => !_blocked.containsKey(a.state);

enum AccountHealthTone { healthy, caution, critical, unknown }

QuotaWindow? _window(AccountRow a) {
  final windows = a.quotaWindows.where(
    (w) => w.hasOfficialQuota && !w.disabled && !w.stale,
  );
  return windows
          .where((w) => w.windowId == '5h' || w.label == '5h')
          .firstOrNull ??
      windows.firstOrNull;
}

AccountHealthTone accountHealthTone(AccountRow a) {
  if (!isAccountSwitchEligible(a) ||
      a.state == AccountState.ACCOUNT_STATE_QUOTA_EXHAUSTED) {
    return AccountHealthTone.critical;
  }
  final w = _window(a);
  if (a.stale || w == null) return AccountHealthTone.unknown;
  if (w.remainingPercent <= 0) return AccountHealthTone.critical;
  return w.remainingPercent <= 25
      ? AccountHealthTone.caution
      : AccountHealthTone.healthy;
}

String accountQuotaHint(AccountRow a) {
  if (!isAccountSwitchEligible(a)) return _blocked[a.state]!;
  if (a.state == AccountState.ACCOUNT_STATE_QUOTA_EXHAUSTED) return '额度耗尽';
  if (a.stale) return '快照已过期';
  final w = _window(a);
  if (w == null) return '额度未知';
  return '${w.label.isEmpty ? w.windowId : w.label} 剩余 ${w.remainingPercent.round()}%'
      .trim();
}

// Older hosts use a family name, optionally followed by "Models", or
// a combined third-party label such as "Family & GPT".
String quotaGroupTitle(String label) {
  final name = label.trim();
  final combined = RegExp(
    r'^([A-Za-z]+) (?:&|and) GPT(?: models)?$',
    caseSensitive: false,
  ).firstMatch(name);
  if (combined != null) return '第三方模型（${combined[1]}）';
  final family = RegExp(r'^([A-Z][a-z]+)(?: Models)?$').firstMatch(name);
  return family == null ? name : '${family[1]} 模型';
}

String? quotaGroupForModel(
  Iterable<String> labels,
  String modelId, {
  required bool knownModel,
}) {
  final id = modelId.toLowerCase();
  if (id.isEmpty) return null;
  final groups = labels.map(quotaGroupTitle).toSet();
  final thirdParty = groups.where((s) => s.startsWith('第三方模型（')).firstOrNull;
  if (thirdParty != null) {
    final family = RegExp(r'（(.+)）').firstMatch(thirdParty)?[1];
    if (id.contains('3p') ||
        (family != null && id.contains(family.toLowerCase()))) {
      return thirdParty;
    }
  }
  final families = groups.where((s) => s.endsWith(' 模型'));
  for (final family in families) {
    if (id.contains(family.split(' ').first.toLowerCase())) return family;
  }
  return knownModel && thirdParty != null && families.length == 1
      ? families.single
      : null;
}

String quotaUpdated(int asOfMs) {
  if (asOfMs <= 0) return '暂无快照';
  final diff = DateTime.now().difference(
    DateTime.fromMillisecondsSinceEpoch(asOfMs),
  );
  if (diff.inMinutes < 1) return '刚刚更新';
  if (diff.inHours < 1) return '${diff.inMinutes} 分钟前更新';
  return '${diff.inHours} 小时前更新';
}
