import 'package:material_ui/material_ui.dart';

import '../../gen/proto/conduit/v3/command.pb.dart';
import '../../gen/proto/conduit/v3/sources.pb.dart';

/// Only changed flags override a new baseline. Concurrent edits to the other
/// flag must survive review and the next explicit save.
class SourceDraft {
  SourceDraft(this.base);
  AgentSources base;
  final changes = <(String, bool), bool>{};
  final forgotten = <String>{};
  final added = <CustomSource>[];
  bool conflict = false;
  bool get dirty =>
      changes.isNotEmpty || forgotten.isNotEmpty || added.isNotEmpty;
  bool checked(DataSource d, bool usage) =>
      changes[(d.sourceId, usage)] ??
      (usage ? d.usageEnabled : d.sessionsEnabled);
  void toggle(DataSource d, bool usage, bool value) {
    final key = (d.sourceId, usage);
    if (value == (usage ? d.usageEnabled : d.sessionsEnabled)) {
      changes.remove(key);
    } else {
      changes[key] = value;
    }
  }

  void rebase(AgentSources next) {
    if (dirty && next.configRev != base.configRev) conflict = true;
    base = next;
  }

  bool get missing =>
      changes.keys.any((k) => !base.sources.any((d) => d.sourceId == k.$1)) ||
      forgotten.any((id) => !base.sources.any((d) => d.sourceId == id));
  bool supports(DataSource d, bool usage) => usage
      ? d.supportsUsage && d.kind != SourceKind.SOURCE_KIND_HISTORY
      : d.supportsSessions;
  void sync() {
    for (final d in base.sources) {
      if (supports(d, true)) toggle(d, true, checked(d, false));
    }
    for (final d in added) {
      d.usageEnabled = d.sessionsEnabled;
    }
  }

  SetDataSourcesRequest request() => SetDataSourcesRequest(
    agentId: base.agentId,
    expectedConfigRev: base.configRev,
    selections: [
      for (final d in base.sources)
        if (!forgotten.contains(d.sourceId) &&
            (changes.containsKey((d.sourceId, true)) ||
                changes.containsKey((d.sourceId, false))))
          SourceSelection(
            sourceId: d.sourceId,
            sessionsEnabled: checked(d, false),
            usageEnabled: checked(d, true),
          ),
    ],
    add: added,
    forgetCustomIds: forgotten,
  );
}

class SourceList extends StatelessWidget {
  const SourceList({
    super.key,
    required this.draft,
    required this.usage,
    required this.changed,
  });
  final SourceDraft draft;
  final bool usage;
  final VoidCallback changed;

  String metadata(DataSource d) {
    final tag = switch (d.kind) {
      SourceKind.SOURCE_KIND_STANDARD => '标准',
      SourceKind.SOURCE_KIND_CUSTOM => '自定义',
      SourceKind.SOURCE_KIND_HISTORY => '历史',
      _ => '已发现',
    };
    final scan = switch (d.scanState) {
      ScanState.SCAN_STATE_PENDING => '等待扫描',
      ScanState.SCAN_STATE_SCANNING => '扫描中',
      ScanState.SCAN_STATE_ERROR => '扫描失败',
      ScanState.SCAN_STATE_UNAVAILABLE => '不可用',
      _ => '',
    };
    return [
      tag,
      if (d.readOnly) '外部只读',
      d.pathHint,
      if (!d.available) '离线',
      scan,
      d.errorCode,
      '近期会话 ${d.recentSessionCount}',
      if (d.lastActivityMs > 0)
        '最近活动 ${DateTime.fromMillisecondsSinceEpoch(d.lastActivityMs.toInt()).toString().substring(0, 16)}',
    ].where((s) => s.isNotEmpty).join(' · ');
  }

  @override
  Widget build(BuildContext context) {
    final count =
        draft.base.sources
            .where(
              (d) =>
                  !draft.forgotten.contains(d.sourceId) &&
                  draft.checked(d, usage),
            )
            .length +
        draft.added
            .where((a) => usage ? a.usageEnabled : a.sessionsEnabled)
            .length;
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(12),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Text(
              '${usage ? "Token 统计来源" : "会话来源"} · $count',
              style: Theme.of(context).textTheme.titleMedium,
            ),
            if (usage) ...[
              const Text('统计包含桌面、CLI、IDE、worker、exec 与子代理。仅选统计不会显示会话内容。'),
              Align(
                alignment: Alignment.centerLeft,
                child: TextButton(
                  onPressed: () {
                    draft.sync();
                    changed();
                  },
                  child: const Text('与会话同步'),
                ),
              ),
            ],
            for (final d in draft.base.sources) ...[
              CheckboxListTile(
                key: ValueKey('${usage ? "usage" : "sessions"}_${d.sourceId}'),
                contentPadding: EdgeInsets.zero,
                title: Text(d.label),
                subtitle: Text(metadata(d)),
                value:
                    !draft.forgotten.contains(d.sourceId) &&
                    draft.checked(d, usage),
                onChanged:
                    !draft.supports(d, usage) ||
                        draft.forgotten.contains(d.sourceId)
                    ? null
                    : (v) {
                        draft.toggle(d, usage, v!);
                        changed();
                      },
              ),
              if (!usage && d.kind == SourceKind.SOURCE_KIND_CUSTOM)
                Align(
                  alignment: Alignment.centerLeft,
                  child: TextButton(
                    onPressed: () {
                      if (!draft.forgotten.add(d.sourceId)) {
                        draft.forgotten.remove(d.sourceId);
                      }
                      changed();
                    },
                    child: Text(
                      draft.forgotten.contains(d.sourceId) ? '撤销忘记' : '忘记自定义目录',
                    ),
                  ),
                ),
            ],
            for (final d in draft.added) ...[
              CheckboxListTile(
                contentPadding: EdgeInsets.zero,
                title: Text(
                  d.label.isEmpty
                      ? '新目录 ${draft.added.indexOf(d) + 1}'
                      : d.label,
                ),
                subtitle: const Text('自定义 · 外部只读 · 待保存'),
                value: usage ? d.usageEnabled : d.sessionsEnabled,
                onChanged: (v) {
                  if (usage) {
                    d.usageEnabled = v!;
                  } else {
                    d.sessionsEnabled = v!;
                  }
                  changed();
                },
              ),
              if (!usage)
                TextButton(
                  onPressed: () {
                    draft.added.remove(d);
                    changed();
                  },
                  child: const Text('移除'),
                ),
            ],
          ],
        ),
      ),
    );
  }
}
