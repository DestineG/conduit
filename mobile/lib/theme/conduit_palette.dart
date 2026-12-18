import 'package:material_ui/material_ui.dart';

@immutable
class ConduitPalette extends ThemeExtension<ConduitPalette> {
  const ConduitPalette({
    required this.brightness,
    required this.canvas,
    required this.surface,
    required this.surfaceElevated,
    required this.surfaceHover,
    required this.segmentActive,
    required this.codeBg,
    required this.border,
    required this.borderStrong,
    required this.textPrimary,
    required this.textSecondary,
    required this.textMuted,
    required this.ctaFill,
    required this.ctaForeground,
    required this.accent,
    required this.cyan,
    required this.emerald,
    required this.amber,
    required this.rose,
    required this.violet,
    required this.diffAddBg,
    required this.diffAddText,
    required this.diffDelBg,
    required this.diffDelText,
    required this.diffHunkBg,
    required this.diffHunkText,
    required this.scrim,
  });

  final Brightness brightness;
  final Color canvas;
  final Color surface;
  final Color surfaceElevated;
  final Color surfaceHover;
  final Color segmentActive;
  final Color codeBg;
  final Color border;
  final Color borderStrong;
  final Color textPrimary;
  final Color textSecondary;
  final Color textMuted;
  final Color ctaFill;
  final Color ctaForeground;
  final Color accent;
  final Color cyan;
  final Color emerald;
  final Color amber;
  final Color rose;
  final Color violet;
  final Color diffAddBg;
  final Color diffAddText;
  final Color diffDelBg;
  final Color diffDelText;
  final Color diffHunkBg;
  final Color diffHunkText;
  final Color scrim;

  Color get roseSoft => rose.withValues(alpha: 0.06);
  Color get accentSoft => accent.withValues(alpha: 0.12);

  static const dark = ConduitPalette(
    brightness: Brightness.dark,
    canvas: Color(0xFF09090B),
    surface: Color(0xFF111114),
    surfaceElevated: Color(0xFF18181C),
    surfaceHover: Color(0xFF202026),
    segmentActive: Color(0xFF2A2A33),
    codeBg: Color(0xFF0D0D10),
    border: Color(0xFF1F1F25),
    borderStrong: Color(0xFF2C2C35),
    textPrimary: Color(0xFFF4F4F6),
    textSecondary: Color(0xFFA1A1AA),
    textMuted: Color(0xFF93939F),
    ctaFill: Color(0xFFF4F4F6),
    ctaForeground: Color(0xFF09090B),
    accent: Color(0xFF60A5FA),
    cyan: Color(0xFF60A5FA),
    emerald: Color(0xFF34D399),
    amber: Color(0xFFFBBF24),
    rose: Color(0xFFF87171),
    violet: Color(0xFFA78BFA),
    diffAddBg: Color(0xFF0D231A),
    diffAddText: Color(0xFF4ADE80),
    diffDelBg: Color(0xFF2A1215),
    diffDelText: Color(0xFFFCA5A5),
    diffHunkBg: Color(0xFF151B28),
    diffHunkText: Color(0xFF93C5FD),
    scrim: Color(0xA6000000),
  );

  static const light = ConduitPalette(
    brightness: Brightness.light,
    canvas: Color(0xFFF7F8FA),
    surface: Color(0xFFFFFFFF),
    surfaceElevated: Color(0xFFF1F3F7),
    surfaceHover: Color(0xFFE8ECF2),
    segmentActive: Color(0xFFFFFFFF),
    codeBg: Color(0xFFF5F7FA),
    border: Color(0xFFE1E5EB),
    borderStrong: Color(0xFFCBD2DD),
    textPrimary: Color(0xFF17191F),
    textSecondary: Color(0xFF475162),
    textMuted: Color(0xFF606773),
    ctaFill: Color(0xFF17191F),
    ctaForeground: Color(0xFFFFFFFF),
    accent: Color(0xFF155ABB),
    cyan: Color(0xFF155ABB),
    emerald: Color(0xFF067052),
    amber: Color(0xFF904B00),
    rose: Color(0xFFA31621),
    violet: Color(0xFF6940B5),
    diffAddBg: Color(0xFFE6F6ED),
    diffAddText: Color(0xFF146C43),
    diffDelBg: Color(0xFFFDECEF),
    diffDelText: Color(0xFFA32134),
    diffHunkBg: Color(0xFFEAF1FF),
    diffHunkText: Color(0xFF194F9C),
    scrim: Color(0x66000000),
  );

  @override
  ConduitPalette copyWith({
    Brightness? brightness,
    Color? canvas,
    Color? surface,
    Color? surfaceElevated,
    Color? surfaceHover,
    Color? segmentActive,
    Color? codeBg,
    Color? border,
    Color? borderStrong,
    Color? textPrimary,
    Color? textSecondary,
    Color? textMuted,
    Color? ctaFill,
    Color? ctaForeground,
    Color? accent,
    Color? cyan,
    Color? emerald,
    Color? amber,
    Color? rose,
    Color? violet,
    Color? diffAddBg,
    Color? diffAddText,
    Color? diffDelBg,
    Color? diffDelText,
    Color? diffHunkBg,
    Color? diffHunkText,
    Color? scrim,
  }) => ConduitPalette(
    brightness: brightness ?? this.brightness,
    canvas: canvas ?? this.canvas,
    surface: surface ?? this.surface,
    surfaceElevated: surfaceElevated ?? this.surfaceElevated,
    surfaceHover: surfaceHover ?? this.surfaceHover,
    segmentActive: segmentActive ?? this.segmentActive,
    codeBg: codeBg ?? this.codeBg,
    border: border ?? this.border,
    borderStrong: borderStrong ?? this.borderStrong,
    textPrimary: textPrimary ?? this.textPrimary,
    textSecondary: textSecondary ?? this.textSecondary,
    textMuted: textMuted ?? this.textMuted,
    ctaFill: ctaFill ?? this.ctaFill,
    ctaForeground: ctaForeground ?? this.ctaForeground,
    accent: accent ?? this.accent,
    cyan: cyan ?? this.cyan,
    emerald: emerald ?? this.emerald,
    amber: amber ?? this.amber,
    rose: rose ?? this.rose,
    violet: violet ?? this.violet,
    diffAddBg: diffAddBg ?? this.diffAddBg,
    diffAddText: diffAddText ?? this.diffAddText,
    diffDelBg: diffDelBg ?? this.diffDelBg,
    diffDelText: diffDelText ?? this.diffDelText,
    diffHunkBg: diffHunkBg ?? this.diffHunkBg,
    diffHunkText: diffHunkText ?? this.diffHunkText,
    scrim: scrim ?? this.scrim,
  );

  @override
  ConduitPalette lerp(ConduitPalette? other, double t) {
    if (other == null) return this;
    return ConduitPalette(
      brightness: t < 0.5 ? brightness : other.brightness,
      canvas: Color.lerp(canvas, other.canvas, t)!,
      surface: Color.lerp(surface, other.surface, t)!,
      surfaceElevated: Color.lerp(surfaceElevated, other.surfaceElevated, t)!,
      surfaceHover: Color.lerp(surfaceHover, other.surfaceHover, t)!,
      segmentActive: Color.lerp(segmentActive, other.segmentActive, t)!,
      codeBg: Color.lerp(codeBg, other.codeBg, t)!,
      border: Color.lerp(border, other.border, t)!,
      borderStrong: Color.lerp(borderStrong, other.borderStrong, t)!,
      textPrimary: Color.lerp(textPrimary, other.textPrimary, t)!,
      textSecondary: Color.lerp(textSecondary, other.textSecondary, t)!,
      textMuted: Color.lerp(textMuted, other.textMuted, t)!,
      ctaFill: Color.lerp(ctaFill, other.ctaFill, t)!,
      ctaForeground: Color.lerp(ctaForeground, other.ctaForeground, t)!,
      accent: Color.lerp(accent, other.accent, t)!,
      cyan: Color.lerp(cyan, other.cyan, t)!,
      emerald: Color.lerp(emerald, other.emerald, t)!,
      amber: Color.lerp(amber, other.amber, t)!,
      rose: Color.lerp(rose, other.rose, t)!,
      violet: Color.lerp(violet, other.violet, t)!,
      diffAddBg: Color.lerp(diffAddBg, other.diffAddBg, t)!,
      diffAddText: Color.lerp(diffAddText, other.diffAddText, t)!,
      diffDelBg: Color.lerp(diffDelBg, other.diffDelBg, t)!,
      diffDelText: Color.lerp(diffDelText, other.diffDelText, t)!,
      diffHunkBg: Color.lerp(diffHunkBg, other.diffHunkBg, t)!,
      diffHunkText: Color.lerp(diffHunkText, other.diffHunkText, t)!,
      scrim: Color.lerp(scrim, other.scrim, t)!,
    );
  }
}

extension ConduitPaletteX on BuildContext {
  ConduitPalette get palette =>
      Theme.of(this).extension<ConduitPalette>() ?? ConduitPalette.dark;
}
