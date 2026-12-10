import 'dart:async';

import 'package:flutter/foundation.dart';

import '../../gen/proto/conduit/v3/event.pb.dart';
import '../../gen/proto/conduit/v3/session.pb.dart';
import '../platform/home_widget_service.dart';

/// L2 pure read-only mirror of gateway `HostSummary`, directly driving
/// Android's 3 home-screen widget sizes (`2x2`, `4x2`, `4x4`) with zero
/// client-side quota polling or session aggregation.
class SummaryMirror extends ChangeNotifier {
  SummaryMirror({HomeWidgetService? homeWidgetService})
      : _homeWidgetService = homeWidgetService ?? HomeWidgetService();

  final HomeWidgetService _homeWidgetService;
  HostSummary? _summary;
  bool _disposed = false;

  HostSummary? get summary => _summary;

  void applySummary(
    HostSummary summary, {
    required bool isConnected,
    required String hostName,
  }) {
    _summary = summary.deepCopy();
    _notify();
    unawaited(
      pushToHomeWidgets(
        isConnected: isConnected,
        hostName: hostName,
      ),
    );
  }

  Future<void> pushToHomeWidgets({
    required bool isConnected,
    required String hostName,
  }) async {
    final s = _summary;
    final topSessions = (s?.topRows ?? const <SessionRow>[])
        .take(4)
        .map(
          (row) => {
            'sessionId': row.sessionId,
            'title': row.title.isNotEmpty ? row.title : '未命名会话',
            'status': _phaseWidgetKey(row.phase),
            'pendingApprovals': row.pendingApprovalCount,
            'agentId': row.agentId,
          },
        )
        .toList();

    _homeWidgetService.scheduleUpdate({
      'connected': isConnected,
      'hostName': hostName,
      'runningCount': s?.runningCount ?? 0,
      'waitingApprovalCount': s?.waitingApprovalCount ?? 0,
      'errorCount': s?.errorCount ?? 0,
      'queueTotal': s?.queueTotal ?? 0,
      'quotaLine': s?.quotaSummaryLine ?? '',
      'topSessions': topSessions,
      'updatedAtMs': s?.updatedAtMs.toInt() ??
          DateTime.now().millisecondsSinceEpoch,
    });
  }

  static String _phaseWidgetKey(SessionPhase phase) {
    switch (phase) {
      case SessionPhase.SESSION_PHASE_WAITING_APPROVAL:
        return 'waiting_approval';
      case SessionPhase.SESSION_PHASE_WAITING_INPUT:
        return 'waiting_input';
      case SessionPhase.SESSION_PHASE_STARTING:
      case SessionPhase.SESSION_PHASE_RUNNING:
      case SessionPhase.SESSION_PHASE_RUNNING_BACKGROUND:
        return 'running';
      case SessionPhase.SESSION_PHASE_BLOCKED:
        return 'error';
      default:
        return 'idle';
    }
  }

  void clear() {
    _summary = null;
    _notify();
  }

  void _notify() {
    if (!_disposed) notifyListeners();
  }

  @override
  void dispose() {
    _disposed = true;
    super.dispose();
  }
}
