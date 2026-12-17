import 'dart:math' as math;

import 'package:flutter/services.dart';
import 'package:flutter_markdown_plus/flutter_markdown_plus.dart';
import 'package:material_ui/material_ui.dart';

import '../core/link/conduit_connection.dart';
import '../gen/proto/conduit/v3/approval.pbenum.dart';
import '../gen/proto/conduit/v3/session.pbenum.dart';
import 'conduit_palette.dart';
export 'conduit_palette.dart';

class ConduitTheme {
  static final tabularMonoStyle = monoStyle.copyWith(
    fontFeatures: const [FontFeature.tabularFigures()],
  );
  ConduitTheme._();

  static const TextStyle monoStyle = TextStyle(
    fontFamily: 'monospace',
    fontSize: 12.5,
    height: 1.45,
  );

  static MarkdownStyleSheet markdownStyleSheet(
    ConduitPalette p, {
    double baseFontSize = 14.5,
  }) {
    final tableBodyColor = p.textPrimary;
    final blockquoteTextColor = p.textPrimary;

    return MarkdownStyleSheet(
      a: TextStyle(
        color: p.cyan,
        decoration: TextDecoration.underline,
        decorationColor: p.cyan,
      ),
      p: TextStyle(color: p.textPrimary, fontSize: baseFontSize, height: 1.55),
      pPadding: const EdgeInsets.only(bottom: 6),
      h1: TextStyle(
        color: p.textPrimary,
        fontSize: 20,
        fontWeight: FontWeight.w700,
        height: 1.35,
      ),
      h2: TextStyle(
        color: p.textPrimary,
        fontSize: 17.5,
        fontWeight: FontWeight.w700,
        height: 1.35,
      ),
      h3: TextStyle(
        color: p.textPrimary,
        fontSize: 15.5,
        fontWeight: FontWeight.w600,
        height: 1.35,
      ),
      h4: TextStyle(
        color: p.textPrimary,
        fontSize: 14.5,
        fontWeight: FontWeight.w600,
      ),
      h5: TextStyle(
        color: tableBodyColor,
        fontSize: 13.5,
        fontWeight: FontWeight.w600,
      ),
      h6: TextStyle(
        color: tableBodyColor,
        fontSize: 13,
        fontWeight: FontWeight.w600,
      ),
      em: TextStyle(color: p.textPrimary, fontStyle: FontStyle.italic),
      strong: TextStyle(color: p.textPrimary, fontWeight: FontWeight.w700),
      del: TextStyle(
        color: p.textSecondary,
        decoration: TextDecoration.lineThrough,
      ),
      blockquote: TextStyle(
        color: blockquoteTextColor,
        fontSize: baseFontSize - 0.5,
        height: 1.5,
      ),
      blockquotePadding: const EdgeInsets.symmetric(
        horizontal: 12,
        vertical: 8,
      ),
      blockquoteDecoration: BoxDecoration(
        color: p.surfaceElevated,
        borderRadius: BorderRadius.circular(8),
        border: Border(left: BorderSide(color: p.borderStrong, width: 2)),
      ),
      listBullet: TextStyle(color: tableBodyColor, fontSize: baseFontSize),
      checkbox: TextStyle(color: p.cyan),
      tableHead: TextStyle(
        color: p.textPrimary,
        fontSize: baseFontSize - 1.5,
        fontWeight: FontWeight.w700,
        height: 1.4,
      ),
      tableBody: TextStyle(
        color: tableBodyColor,
        fontSize: baseFontSize - 1.5,
        height: 1.4,
      ),
      tableHeadAlign: TextAlign.left,
      tableBorder: TableBorder.all(color: p.border, width: 1),
      tableCellsPadding: const EdgeInsets.symmetric(
        horizontal: 10,
        vertical: 7,
      ),
      tableCellsDecoration: BoxDecoration(color: p.surface),
      code: monoStyle.copyWith(
        color: p.cyan,
        backgroundColor: p.surfaceElevated,
        fontSize: 12.5,
      ),
      codeblockDecoration: BoxDecoration(
        color: p.codeBg,
        borderRadius: BorderRadius.circular(10),
        border: Border.all(color: p.border),
      ),
      codeblockPadding: const EdgeInsets.all(12),
      horizontalRuleDecoration: BoxDecoration(
        border: Border(top: BorderSide(color: p.border)),
      ),
    );
  }

  static ThemeData dark() => _buildTheme(ConduitPalette.dark);
  static ThemeData light() => _buildTheme(ConduitPalette.light);

  static SystemUiOverlayStyle overlay(ConduitPalette p) {
    final dark = p.brightness == Brightness.dark;
    return (dark ? SystemUiOverlayStyle.light : SystemUiOverlayStyle.dark)
        .copyWith(
          statusBarColor: Colors.transparent,
          systemNavigationBarColor: p.surface,
          systemNavigationBarIconBrightness: dark
              ? Brightness.light
              : Brightness.dark,
        );
  }

  static ThemeData _buildTheme(ConduitPalette p) {
    final scheme = ColorScheme.fromSeed(
      seedColor: p.accent,
      brightness: p.brightness,
      primary: p.accent,
      secondary: p.cyan,
      surface: p.surface,
      error: p.rose,
      onPrimary: p.ctaForeground,
      onSecondary: p.ctaForeground,
      onError: p.ctaForeground,
      onSurface: p.textPrimary,
      onSurfaceVariant: p.textSecondary,
      outline: p.borderStrong,
      outlineVariant: p.border,
      scrim: p.scrim,
    );
    return ThemeData(
      useMaterial3: true,
      extensions: [p],
      colorScheme: scheme,
      scaffoldBackgroundColor: p.canvas,
      canvasColor: p.canvas,
      dividerColor: p.border,
      appBarTheme: AppBarTheme(
        systemOverlayStyle: overlay(p),
        backgroundColor: p.canvas,
        foregroundColor: p.textPrimary,
        elevation: 0,
        scrolledUnderElevation: 0,
        surfaceTintColor: Colors.transparent,
        titleTextStyle: TextStyle(
          color: p.textPrimary,
          fontSize: 18,
          fontWeight: FontWeight.w600,
          letterSpacing: -0.2,
        ),
      ),
      cardTheme: CardThemeData(
        color: p.surface,
        elevation: 0,
        margin: EdgeInsets.zero,
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(14),
          side: BorderSide(color: p.border),
        ),
      ),
      inputDecorationTheme: InputDecorationTheme(
        filled: true,
        fillColor: p.surfaceElevated,
        hintStyle: TextStyle(color: p.textMuted, fontSize: 14),
        contentPadding: const EdgeInsets.symmetric(
          horizontal: 14,
          vertical: 12,
        ),
        border: OutlineInputBorder(
          borderRadius: BorderRadius.circular(10),
          borderSide: BorderSide(color: p.border),
        ),
        enabledBorder: OutlineInputBorder(
          borderRadius: BorderRadius.circular(10),
          borderSide: BorderSide(color: p.border),
        ),
        focusedBorder: OutlineInputBorder(
          borderRadius: BorderRadius.circular(10),
          borderSide: BorderSide(color: p.accent, width: 1.4),
        ),
      ),
      navigationBarTheme: NavigationBarThemeData(
        backgroundColor: p.surface,
        indicatorColor: p.surfaceHover,
        iconTheme: WidgetStateProperty.resolveWith(
          (states) => IconThemeData(
            color: states.contains(WidgetState.selected)
                ? p.textPrimary
                : p.textSecondary,
          ),
        ),
        labelTextStyle: WidgetStateProperty.resolveWith((states) {
          final selected = states.contains(WidgetState.selected);
          return TextStyle(
            fontSize: 12,
            fontWeight: selected ? FontWeight.w600 : FontWeight.w400,
            color: selected ? p.textPrimary : p.textSecondary,
          );
        }),
      ),
      snackBarTheme: SnackBarThemeData(
        actionTextColor: p.accent,
        closeIconColor: p.textPrimary,
        backgroundColor: p.surfaceElevated,
        contentTextStyle: TextStyle(color: p.textPrimary),
        behavior: SnackBarBehavior.floating,
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(10),
          side: BorderSide(color: p.borderStrong),
        ),
      ),
      textSelectionTheme: TextSelectionThemeData(
        cursorColor: p.accent,
        selectionColor: p.accent.withValues(alpha: 0.28),
        selectionHandleColor: p.accent,
      ),
      bottomSheetTheme: BottomSheetThemeData(
        backgroundColor: p.surface,
        modalBackgroundColor: p.surface,
        surfaceTintColor: Colors.transparent,
        modalBarrierColor: p.scrim,
        shape: const RoundedRectangleBorder(
          borderRadius: BorderRadius.vertical(top: Radius.circular(20)),
        ),
      ),
      dialogTheme: DialogThemeData(
        barrierColor: p.scrim,
        backgroundColor: p.surface,
        surfaceTintColor: Colors.transparent,
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(14),
          side: BorderSide(color: p.borderStrong),
        ),
      ),
    );
  }
}

/// Phase controls presentation only. The server mask owns available actions.
extension SessionPhasePresentation on SessionPhase {
  bool get showElapsed => const {
    SessionPhase.SESSION_PHASE_STARTING,
    SessionPhase.SESSION_PHASE_RUNNING,
    SessionPhase.SESSION_PHASE_RUNNING_BACKGROUND,
    SessionPhase.SESSION_PHASE_CANCELLING,
  }.contains(this);
  bool get showCollaboration =>
      this == SessionPhase.SESSION_PHASE_RUNNING_BACKGROUND;
  bool get showStopping => this == SessionPhase.SESSION_PHASE_CANCELLING;
  bool get showOfflineHint => this == SessionPhase.SESSION_PHASE_UNKNOWN;
}

/// Visual metadata for [SessionPhase].
({String label, Color color, IconData icon}) sessionPhaseIconMeta(
  SessionPhase phase, [
  ConduitPalette p = ConduitPalette.dark,
]) {
  switch (phase) {
    case SessionPhase.SESSION_PHASE_WAITING_APPROVAL:
      return (label: '等待审批', color: p.amber, icon: Icons.gpp_maybe_rounded);
    case SessionPhase.SESSION_PHASE_STARTING:
    case SessionPhase.SESSION_PHASE_RUNNING:
    case SessionPhase.SESSION_PHASE_RUNNING_BACKGROUND:
      return (label: '运行中', color: p.emerald, icon: Icons.bolt_rounded);
    case SessionPhase.SESSION_PHASE_CANCELLING:
      return (
        label: '正在停止…',
        color: p.amber,
        icon: Icons.hourglass_top_rounded,
      );
    case SessionPhase.SESSION_PHASE_UNKNOWN:
      return (label: '未同步', color: p.textMuted, icon: Icons.cloud_off_rounded);
    case SessionPhase.SESSION_PHASE_WAITING_INPUT:
      return (
        label: '等待输入',
        color: p.cyan,
        icon: Icons.chat_bubble_outline_rounded,
      );
    case SessionPhase.SESSION_PHASE_BLOCKED:
      return (label: '已阻塞', color: p.rose, icon: Icons.error_outline_rounded);
    case SessionPhase.SESSION_PHASE_IDLE:
    default:
      return (label: '空闲', color: p.textSecondary, icon: Icons.circle_outlined);
  }
}

/// Visual metadata for [RiskLevel].
({String label, Color color}) riskLevelMeta(RiskLevel level, ConduitPalette p) {
  switch (level) {
    case RiskLevel.RISK_LEVEL_CRITICAL:
      return (label: '极高风险', color: p.rose);
    case RiskLevel.RISK_LEVEL_HIGH:
      return (label: '高风险', color: p.rose);
    case RiskLevel.RISK_LEVEL_MEDIUM:
      return (label: '中风险', color: p.amber);
    case RiskLevel.RISK_LEVEL_LOW:
      return (label: '低风险', color: p.cyan);
    default:
      return (label: '待确认', color: p.amber);
  }
}

/// Visual metadata for [ConnectionStatus].
({String label, Color color}) connectionStatusMeta(
  ConnectionStatus status,
  ConduitPalette p,
) {
  switch (status) {
    case ConnectionStatus.connected:
      return (label: '已加密连接', color: p.emerald);
    case ConnectionStatus.connecting:
      return (label: '连接中...', color: p.cyan);
    case ConnectionStatus.handshaking:
      return (label: 'E2EE 握手中...', color: p.cyan);
    case ConnectionStatus.reconnecting:
      return (label: '断线重连中...', color: p.amber);
    case ConnectionStatus.error:
      return (label: '连接失败', color: p.rose);
    case ConnectionStatus.disconnected:
      return (label: '未连接', color: p.textMuted);
  }
}

/// Phase indicator dot: renders a muted dashed circle for `SESSION_PHASE_UNKNOWN`
/// and a solid circle for all other phases.
class SessionPhaseDot extends StatelessWidget {
  const SessionPhaseDot({
    super.key,
    required this.phase,
    required this.color,
    this.size = 8,
  });

  final SessionPhase phase;
  final Color color;
  final double size;

  @override
  Widget build(BuildContext context) {
    if (phase == SessionPhase.SESSION_PHASE_UNKNOWN) {
      return SizedBox(
        key: const Key('phase_dot_unknown'),
        width: size,
        height: size,
        child: CustomPaint(painter: _DashedCirclePainter(color: color)),
      );
    }
    return Container(
      width: size,
      height: size,
      decoration: BoxDecoration(color: color, shape: BoxShape.circle),
    );
  }
}

class _DashedCirclePainter extends CustomPainter {
  const _DashedCirclePainter({required this.color});

  final Color color;

  @override
  void paint(Canvas canvas, Size size) {
    final paint = Paint()
      ..color = color
      ..style = PaintingStyle.stroke
      ..strokeWidth = 1.4;
    final rect = Rect.fromLTWH(0.7, 0.7, size.width - 1.4, size.height - 1.4);
    const dashCount = 4;
    const sweep = (math.pi * 2) / (dashCount * 2);
    for (var i = 0; i < dashCount; i++) {
      canvas.drawArc(rect, i * sweep * 2, sweep, false, paint);
    }
  }

  @override
  bool shouldRepaint(covariant _DashedCirclePainter oldDelegate) =>
      oldDelegate.color != color;
}
