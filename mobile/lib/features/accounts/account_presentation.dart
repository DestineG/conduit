import '../../gen/proto/conduit/v3/account.pb.dart';

String accountTitle(AccountRow account) {
  final hint = account.identityHint.trim();
  if (account.kind == AccountKind.ACCOUNT_KIND_HOST_MANAGED) {
    return hint.isEmpty ? '桌面端账号' : hint;
  }
  final label = account.label.trim();
  if (hint.isNotEmpty && const {'', '默认账号', '桌面端账号'}.contains(label)) {
    return hint;
  }
  return label.isEmpty ? account.accountId : label;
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
