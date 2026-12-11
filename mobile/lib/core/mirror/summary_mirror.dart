import 'dart:async';

import 'package:flutter/foundation.dart';

import '../../gen/proto/conduit/v3/event.pb.dart';
import '../../gen/proto/conduit/v3/session.pb.dart';
import '../link/conduit_connection.dart';
import '../platform/home_widget_service.dart';

/// L2 pure read-only mirror of gateway `HostSummary`, directly driving
/// Android's 3 home-screen widget sizes (`2x2`, `4x2`, `4x4`) with strict
/// snake_case JSON alignment to `ConduitWidgetProvider.kt`.
class SummaryMirror extends ChangeNotifier {
  SummaryMirror({HomeWidgetService? homeWidgetService})
      : _homeWidgetService = homeWidgetService ?? HomeWidgetService();

  final HomeWidgetService _homeWidgetService;
  HostSummary? _summary;
  bool _hasPushedRealSummary = false;
  bool _disposed = false;

  HostSummary? get summary => _summary;
  HomeWidgetService get widgetService => _homeWidgetService;

  void applySummary(
    HostSummary summary, {
    required bool isPaired,
    required bool isConnected,
    required ConnectionStatus status,
    required String hostName,
    List<SessionRow> fallbackSessions = const [],
  }) {
    _summary = summary.deepCopy();
    final isFirstRealSummary = !_hasPushedRealSummary;
    _hasPushedRealSummary = true;
    _notify();
    unawaited(
      pushToHomeWidgets(
        isPaired: isPaired,
        isConnected: isConnected,
        status: status,
        hostName: hostName,
        fallbackSessions: fallbackSessions,
        immediate: isFirstRealSummary,
      ),
    );
  }

  /// Builds the exact snake_case JSON payload expected by `ConduitWidgetProvider.kt`.
  Map<String, dynamic> buildWidgetPayload({
    required bool isPaired,
    required bool isConnected,
    required ConnectionStatus status,
    required String hostName,
    List<SessionRow> fallbackSessions = const [],
  }) {
    final s = _summary;
    final rawRows = (s != null && s.topRows.isNotEmpty)
        ? s.topRows
        : fallbackSessions;
    final sessions = rawRows.take(5).map((row) {
      final statusKey = _phaseWidgetKey(row.phase, row.attentionFlags);
      return <String, dynamic>{
        'session_id': row.sessionId,
        'title': row.title.isNotEmpty ? row.title : '未命名会话',
        'status': statusKey,
        'badge': _rowBadgeLabel(row, statusKey),
        'agent_id': row.agentId,
      };
    }).toList();

    return <String, dynamic>{
      'paired': isPaired,
      'connected': isConnected,
      'host_name': hostName.isNotEmpty ? hostName : 'Conduit',
      'status_label': _connectionStatusLabel(status, isConnected: isConnected),
      'running_count': s?.runningCount ?? 0,
      'waiting_approval_count': s?.waitingApprovalCount ?? 0,
      'error_count': s?.errorCount ?? 0,
      'queue_total': s?.queueTotal ?? 0,
      'quota_line': s?.quotaSummaryLine ?? '',
      'sessions': sessions,
      'updated_at_ms': s?.updatedAtMs.toInt() ??
          DateTime.now().millisecondsSinceEpoch,
    };
  }

  Future<void> pushToHomeWidgets({
    required bool isPaired,
    required bool isConnected,
    required ConnectionStatus status,
    required String hostName,
    List<SessionRow> fallbackSessions = const [],
    bool immediate = false,
  }) async {
    final payload = buildWidgetPayload(
      isPaired: isPaired,
      isConnected: isConnected,
      status: status,
      hostName: hostName,
      fallbackSessions: fallbackSessions,
    );
    _homeWidgetService.scheduleUpdate(payload, immediate: immediate);
  }

  static String _connectionStatusLabel(
    ConnectionStatus status, {
    required bool isConnected,
  }) {
    if (isConnected) return '已连接';
    switch (status) {
      case ConnectionStatus.connected:
        return '已连接';
      case ConnectionStatus.connecting:
      case ConnectionStatus.handshaking:
        return '连接中';
      case ConnectionStatus.reconnecting:
        return '重连中';
      case ConnectionStatus.error:
      case ConnectionStatus.disconnected:
        return '未连接';
    }
  }

  static String _phaseWidgetKey(SessionPhase phase, int attentionFlags) {
    switch (phase) {
      case SessionPhase.SESSION_PHASE_WAITING_APPROVAL:
        return 'waiting_approval';
      case SessionPhase.SESSION_PHASE_WAITING_INPUT:
        return 'waiting_input';
      case SessionPhase.SESSION_PHASE_STARTING:
      case SessionPhase.SESSION_PHASE_RUNNING:
      case SessionPhase.SESSION_PHASE_RUNNING_BACKGROUND:
      case SessionPhase.SESSION_PHASE_CANCELLING:
        return 'running';
      case SessionPhase.SESSION_PHASE_UNKNOWN:
        return 'unknown';
      case SessionPhase.SESSION_PHASE_BLOCKED:
        return 'error';
      default:
        if ((attentionFlags & AttentionFlag.ATTENTION_FLAG_ERROR.value) != 0) {
          return 'error';
        }
        return 'idle';
    }
  }

  static String _rowBadgeLabel(SessionRow row, String statusKey) {
    if (row.pendingApprovalCount > 0) {
      return '待审 ${row.pendingApprovalCount}';
    }
    if (row.phaseLabel.isNotEmpty) return row.phaseLabel;
    switch (statusKey) {
      case 'waiting_approval':
        return '待审批';
      case 'waiting_input':
        return '待输入';
      case 'running':
        return '运行中';
      case 'error':
        return '异常';
      case 'unknown':
        return '未同步';
      default:
        return '空闲';
    }
  }

  void clear() {
    _summary = null;
    _hasPushedRealSummary = false;
    _notify();
  }

  void _notify() {
    if (!_disposed) notifyListeners();
  }

  @override
  void dispose() {
    _disposed = true;
    _homeWidgetService.dispose();
    super.dispose();
  }
}
