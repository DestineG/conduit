import 'dart:math' as math;

import 'package:flutter_markdown_plus/flutter_markdown_plus.dart';
import 'package:material_ui/material_ui.dart';

import '../core/link/conduit_connection.dart';
import '../gen/proto/conduit/v3/approval.pbenum.dart';
import '../gen/proto/conduit/v3/session.pbenum.dart';

/// Dark developer-tool design tokens for Conduit Mobile.
class ConduitColors {
  static const surfaceHover = Color(0xFF202026);
  static const ctaFill = Color(0xFFF4F4F6);
  static const ctaForeground = Color(0xFF09090B);
  ConduitColors._();

  static const Color canvas = Color(0xFF09090B);
  static const Color surface = Color(0xFF111114);
  static const Color surfaceElevated = Color(0xFF18181C);
  static const Color codeBg = Color(0xFF0D0D10);
  static const Color border = Color(0xFF1F1F25);
  static const Color borderStrong = Color(0xFF2C2C35);

  static const Color textPrimary = Color(0xFFF4F4F6);
  static const Color textSecondary = Color(0xFFA1A1AA);
  static const Color textMuted = Color(0xFF6B6B76);

  static const Color accent = Color(0xFF60A5FA);
  static const Color cyan = Color(0xFF60A5FA);
  static const Color emerald = Color(0xFF34D399);
  static const Color amber = Color(0xFFFBBF24);
  static const Color rose = Color(0xFFF87171);
  static const Color violet = Color(0xFFA78BFA);

  static const Color diffAddBg = Color(0xFF0D231A);
  static const Color diffAddText = Color(0xFF4ADE80);
  static const Color diffDelBg = Color(0xFF2A1215);
  static const Color diffDelText = Color(0xFFFCA5A5);
  static const Color diffHunkBg = Color(0xFF151B28);
  static const Color diffHunkText = Color(0xFF93C5FD);
}

class ConduitTheme {
  static final tabularMonoStyle = monoStyle.copyWith(
    fontFeatures: const [FontFeature.tabularFigures()],
  );
  ConduitTheme._();

  static const TextStyle monoStyle = TextStyle(
    fontFamily: 'monospace',
    fontSize: 12.5,
    height: 1.45,
    color: ConduitColors.textPrimary,
  );

  /// Unified high-contrast dark-mode [MarkdownStyleSheet] so tables, blockquotes,
  /// headings, emphasis, links, and code blocks never fall back to dark text.
  static MarkdownStyleSheet markdownStyleSheet({double baseFontSize = 14.5}) {
    const tableBodyColor = ConduitColors.textPrimary;
    const blockquoteTextColor = ConduitColors.textPrimary;

    return MarkdownStyleSheet(
      a: const TextStyle(
        color: ConduitColors.cyan,
        decoration: TextDecoration.underline,
        decorationColor: ConduitColors.cyan,
      ),
      p: TextStyle(
        color: ConduitColors.textPrimary,
        fontSize: baseFontSize,
        height: 1.55,
      ),
      pPadding: const EdgeInsets.only(bottom: 6),
      h1: const TextStyle(
        color: ConduitColors.textPrimary,
        fontSize: 20,
        fontWeight: FontWeight.w700,
        height: 1.35,
      ),
      h2: const TextStyle(
        color: ConduitColors.textPrimary,
        fontSize: 17.5,
        fontWeight: FontWeight.w700,
        height: 1.35,
      ),
      h3: const TextStyle(
        color: ConduitColors.textPrimary,
        fontSize: 15.5,
        fontWeight: FontWeight.w600,
        height: 1.35,
      ),
      h4: const TextStyle(
        color: ConduitColors.textPrimary,
        fontSize: 14.5,
        fontWeight: FontWeight.w600,
      ),
      h5: const TextStyle(
        color: tableBodyColor,
        fontSize: 13.5,
        fontWeight: FontWeight.w600,
      ),
      h6: const TextStyle(
        color: tableBodyColor,
        fontSize: 13,
        fontWeight: FontWeight.w600,
      ),
      em: const TextStyle(
        color: ConduitColors.textPrimary,
        fontStyle: FontStyle.italic,
      ),
      strong: const TextStyle(
        color: ConduitColors.textPrimary,
        fontWeight: FontWeight.w700,
      ),
      del: const TextStyle(
        color: ConduitColors.textSecondary,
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
        color: ConduitColors.surfaceElevated,
        borderRadius: BorderRadius.circular(8),
        border: const Border(
          left: BorderSide(color: ConduitColors.borderStrong, width: 2),
        ),
      ),
      listBullet: TextStyle(color: tableBodyColor, fontSize: baseFontSize),
      checkbox: const TextStyle(color: ConduitColors.cyan),
      tableHead: TextStyle(
        color: ConduitColors.textPrimary,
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
      tableBorder: TableBorder.all(color: ConduitColors.border, width: 1),
      tableCellsPadding: const EdgeInsets.symmetric(
        horizontal: 10,
        vertical: 7,
      ),
      tableCellsDecoration: const BoxDecoration(color: ConduitColors.surface),
      code: monoStyle.copyWith(
        color: ConduitColors.cyan,
        backgroundColor: ConduitColors.surfaceElevated,
        fontSize: 12.5,
      ),
      codeblockDecoration: BoxDecoration(
        color: ConduitColors.codeBg,
        borderRadius: BorderRadius.circular(10),
        border: Border.all(color: ConduitColors.border),
      ),
      codeblockPadding: const EdgeInsets.all(12),
      horizontalRuleDecoration: const BoxDecoration(
        border: Border(top: BorderSide(color: ConduitColors.border)),
      ),
    );
  }

  static ThemeData dark() {
    const scheme = ColorScheme.dark(
      primary: ConduitColors.accent,
      secondary: ConduitColors.cyan,
      surface: ConduitColors.surface,
      error: ConduitColors.rose,
      onPrimary: Colors.white,
      onSecondary: ConduitColors.canvas,
      onSurface: ConduitColors.textPrimary,
      onError: Colors.white,
    );

    return ThemeData(
      useMaterial3: true,
      brightness: Brightness.dark,
      colorScheme: scheme,
      scaffoldBackgroundColor: ConduitColors.canvas,
      canvasColor: ConduitColors.canvas,
      dividerColor: ConduitColors.border,
      appBarTheme: const AppBarTheme(
        backgroundColor: ConduitColors.canvas,
        foregroundColor: ConduitColors.textPrimary,
        elevation: 0,
        scrolledUnderElevation: 0,
        surfaceTintColor: Colors.transparent,
        titleTextStyle: TextStyle(
          color: ConduitColors.textPrimary,
          fontSize: 18,
          fontWeight: FontWeight.w600,
          letterSpacing: -0.2,
        ),
      ),
      cardTheme: CardThemeData(
        color: ConduitColors.surface,
        elevation: 0,
        margin: EdgeInsets.zero,
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(14),
          side: const BorderSide(color: ConduitColors.border),
        ),
      ),
      inputDecorationTheme: InputDecorationTheme(
        filled: true,
        fillColor: ConduitColors.surfaceElevated,
        hintStyle: const TextStyle(
          color: ConduitColors.textMuted,
          fontSize: 14,
        ),
        contentPadding: const EdgeInsets.symmetric(
          horizontal: 14,
          vertical: 12,
        ),
        border: OutlineInputBorder(
          borderRadius: BorderRadius.circular(10),
          borderSide: const BorderSide(color: ConduitColors.border),
        ),
        enabledBorder: OutlineInputBorder(
          borderRadius: BorderRadius.circular(10),
          borderSide: const BorderSide(color: ConduitColors.border),
        ),
        focusedBorder: OutlineInputBorder(
          borderRadius: BorderRadius.circular(10),
          borderSide: const BorderSide(color: ConduitColors.accent, width: 1.4),
        ),
      ),
      navigationBarTheme: NavigationBarThemeData(
        backgroundColor: ConduitColors.surface,
        indicatorColor: ConduitColors.surfaceHover,
        iconTheme: WidgetStateProperty.resolveWith(
          (states) => IconThemeData(
            color: states.contains(WidgetState.selected)
                ? ConduitColors.textPrimary
                : ConduitColors.textSecondary,
          ),
        ),
        labelTextStyle: WidgetStateProperty.resolveWith((states) {
          final selected = states.contains(WidgetState.selected);
          return TextStyle(
            fontSize: 12,
            fontWeight: selected ? FontWeight.w600 : FontWeight.w400,
            color: selected
                ? ConduitColors.textPrimary
                : ConduitColors.textSecondary,
          );
        }),
      ),
      snackBarTheme: SnackBarThemeData(
        backgroundColor: ConduitColors.surfaceElevated,
        contentTextStyle: const TextStyle(color: ConduitColors.textPrimary),
        behavior: SnackBarBehavior.floating,
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(10),
          side: const BorderSide(color: ConduitColors.borderStrong),
        ),
      ),
      textSelectionTheme: TextSelectionThemeData(
        cursorColor: ConduitColors.accent,
        selectionColor: ConduitColors.accent.withValues(alpha: 0.28),
        selectionHandleColor: ConduitColors.accent,
      ),
      bottomSheetTheme: BottomSheetThemeData(
        backgroundColor: ConduitColors.surface,
        modalBackgroundColor: ConduitColors.surface,
        surfaceTintColor: Colors.transparent,
        modalBarrierColor: Colors.black.withValues(alpha: 0.65),
        shape: const RoundedRectangleBorder(
          borderRadius: BorderRadius.vertical(top: Radius.circular(20)),
        ),
      ),
      dialogTheme: DialogThemeData(
        backgroundColor: ConduitColors.surface,
        surfaceTintColor: Colors.transparent,
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(14),
          side: const BorderSide(color: ConduitColors.borderStrong),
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
  SessionPhase phase,
) {
  switch (phase) {
    case SessionPhase.SESSION_PHASE_WAITING_APPROVAL:
      return (
        label: '等待审批',
        color: ConduitColors.amber,
        icon: Icons.gpp_maybe_rounded,
      );
    case SessionPhase.SESSION_PHASE_STARTING:
    case SessionPhase.SESSION_PHASE_RUNNING:
    case SessionPhase.SESSION_PHASE_RUNNING_BACKGROUND:
      return (
        label: '运行中',
        color: ConduitColors.emerald,
        icon: Icons.bolt_rounded,
      );
    case SessionPhase.SESSION_PHASE_CANCELLING:
      return (
        label: '正在停止…',
        color: ConduitColors.amber,
        icon: Icons.hourglass_top_rounded,
      );
    case SessionPhase.SESSION_PHASE_UNKNOWN:
      return (
        label: '未同步',
        color: ConduitColors.textMuted,
        icon: Icons.cloud_off_rounded,
      );
    case SessionPhase.SESSION_PHASE_WAITING_INPUT:
      return (
        label: '等待输入',
        color: ConduitColors.cyan,
        icon: Icons.chat_bubble_outline_rounded,
      );
    case SessionPhase.SESSION_PHASE_BLOCKED:
      return (
        label: '已阻塞',
        color: ConduitColors.rose,
        icon: Icons.error_outline_rounded,
      );
    case SessionPhase.SESSION_PHASE_IDLE:
    default:
      return (
        label: '空闲',
        color: ConduitColors.textSecondary,
        icon: Icons.circle_outlined,
      );
  }
}

/// Visual metadata for [RiskLevel].
({String label, Color color}) riskLevelMeta(RiskLevel level) {
  switch (level) {
    case RiskLevel.RISK_LEVEL_CRITICAL:
      return (label: '极高风险', color: ConduitColors.rose);
    case RiskLevel.RISK_LEVEL_HIGH:
      return (label: '高风险', color: Color(0xFFFF6B6B));
    case RiskLevel.RISK_LEVEL_MEDIUM:
      return (label: '中风险', color: ConduitColors.amber);
    case RiskLevel.RISK_LEVEL_LOW:
      return (label: '低风险', color: ConduitColors.cyan);
    default:
      return (label: '待确认', color: ConduitColors.amber);
  }
}

/// Visual metadata for [ConnectionStatus].
({String label, Color color}) connectionStatusMeta(ConnectionStatus status) {
  switch (status) {
    case ConnectionStatus.connected:
      return (label: '已加密连接', color: ConduitColors.emerald);
    case ConnectionStatus.connecting:
      return (label: '连接中...', color: ConduitColors.cyan);
    case ConnectionStatus.handshaking:
      return (label: 'E2EE 握手中...', color: ConduitColors.cyan);
    case ConnectionStatus.reconnecting:
      return (label: '断线重连中...', color: ConduitColors.amber);
    case ConnectionStatus.error:
      return (label: '连接失败', color: ConduitColors.rose);
    case ConnectionStatus.disconnected:
      return (label: '未连接', color: ConduitColors.textMuted);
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
