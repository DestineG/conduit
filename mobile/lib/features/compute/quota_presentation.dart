import '../../gen/proto/conduit/v3/session.pb.dart';
import '../../gen/proto/conduit/v3/control.pb.dart';

typedef AgentInfo = AgentRow;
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

// Older hosts use a family name, optionally followed by "Models", or
// a combined third-party label such as "Family & GPT".
String quotaGroupTitle(QuotaWindow window) {
  final label = window.groupLabel.trim();
  if (label.isNotEmpty) return label;
  final legacy = window.windowId.split(':').first;
  return _legacyGroup(legacy) ?? '';
}

String? _legacyGroup(String label) {
  final name = label.trim();
  final combined = RegExp(
    r'^([A-Za-z]+) (?:&|and) GPT(?: models)?$',
    caseSensitive: false,
  ).firstMatch(name);
  if (combined != null) return '第三方模型（${combined[1]}）';
  final family = RegExp(r'^([A-Z][a-z]+)(?: Models)?$').firstMatch(name);
  return family == null ? null : '${family[1]} 模型';
}

String? quotaGroupForModel(
  Iterable<String> labels,
  String modelId, {
  required bool knownModel,
}) {
  final id = modelId.toLowerCase();
  if (id.isEmpty) return null;
  final groups = labels.where((label) => label.isNotEmpty).toSet();
  String? thirdParty;
  for (final label in groups) {
    final lower = label.toLowerCase();
    final combined =
        lower.startsWith('第三方模型（') ||
        lower.contains(' & gpt') ||
        lower.contains(' and gpt');
    if (combined) thirdParty = label;
    final family = lower.startsWith('第三方模型（')
        ? lower.split('（').last.split('）').first
        : lower.split(' ').first;
    if ((combined && id.contains('3p')) ||
        (family.isNotEmpty && id.contains(family))) {
      return label;
    }
  }
  if (knownModel &&
      !id.startsWith('gpt-') &&
      thirdParty != null &&
      groups.length == 2) {
    return groups.firstWhere((label) => label != thirdParty);
  }
  return null;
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
