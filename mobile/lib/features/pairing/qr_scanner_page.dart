import 'dart:io';

import 'package:image_picker/image_picker.dart';
import 'package:material_ui/material_ui.dart';
import 'package:mobile_scanner/mobile_scanner.dart';

import '../../theme/conduit_theme.dart';
import '../../widgets/conduit_snackbar.dart';

/// Dark-mode QR code scanner page for `conduit://pair?...` tickets.
/// Supports live camera scanning AND picking a QR image from the system
/// photo picker (Android 13+ Photo Picker requires zero storage permissions
/// and works independently even when camera permission is denied or absent).
class QrScannerPage extends StatefulWidget {
  const QrScannerPage({super.key, this.pickImagePath, this.analyzeImagePath});

  /// Optional test hook overriding `ImagePicker.pickImage`.
  final Future<String?> Function()? pickImagePath;

  /// Optional test hook overriding `MobileScannerController.analyzeImage`.
  final Future<String?> Function(String path)? analyzeImagePath;

  @override
  State<QrScannerPage> createState() => _QrScannerPageState();
}

class _QrScannerPageState extends State<QrScannerPage> {
  final MobileScannerController _scannerController = MobileScannerController(
    detectionSpeed: DetectionSpeed.noDuplicates,
    formats: const [BarcodeFormat.qrCode],
  );
  final ImagePicker _imagePicker = ImagePicker();

  bool _handled = false;
  bool _torchEnabled = false;
  bool _isAnalyzingImage = false;
  DateTime? _lastInvalidWarningAt;

  @override
  void dispose() {
    _scannerController.dispose();
    super.dispose();
  }

  void _onDetect(BarcodeCapture capture) {
    if (_handled) return;
    for (final barcode in capture.barcodes) {
      final raw = barcode.rawValue?.trim() ?? '';
      if (raw.isEmpty) continue;
      if (raw.startsWith('conduit://pair')) {
        _handled = true;
        _scannerController.stop();
        if (mounted) {
          Navigator.of(context).pop(raw);
        }
        return;
      }
      final now = DateTime.now();
      if (_lastInvalidWarningAt == null ||
          now.difference(_lastInvalidWarningAt!) > const Duration(seconds: 2)) {
        _lastInvalidWarningAt = now;
        if (mounted) {
          showConduitSnackBar(
            ScaffoldMessenger.of(context),
            '非 Conduit 配对二维码，请扫描桌面端生成的二维码',
          );
        }
      }
    }
  }

  Future<void> _pickAndAnalyzeImage() async {
    if (_isAnalyzingImage || _handled) return;
    setState(() => _isAnalyzingImage = true);

    String? tempPath;
    final usedSystemPicker = widget.pickImagePath == null;
    try {
      if (widget.pickImagePath != null) {
        tempPath = await widget.pickImagePath!();
      } else {
        final picked = await _imagePicker.pickImage(
          source: ImageSource.gallery,
          maxWidth: 2048,
          maxHeight: 2048,
        );
        tempPath = picked?.path;
      }
      if (!mounted || tempPath == null || tempPath.trim().isEmpty) return;

      String? matchedUri;
      if (widget.analyzeImagePath != null) {
        final raw = (await widget.analyzeImagePath!(tempPath))?.trim() ?? '';
        if (raw.startsWith('conduit://pair')) {
          matchedUri = raw;
        }
      } else {
        final capture = await _scannerController.analyzeImage(
          tempPath,
          formats: const [BarcodeFormat.qrCode],
        );
        if (capture != null) {
          for (final barcode in capture.barcodes) {
            final raw = barcode.rawValue?.trim() ?? '';
            if (raw.startsWith('conduit://pair')) {
              matchedUri = raw;
              break;
            }
          }
        }
      }

      if (!mounted) return;
      if (matchedUri != null) {
        _handled = true;
        await _scannerController.stop();
        if (mounted) {
          Navigator.of(context).pop(matchedUri);
        }
      } else {
        showConduitSnackBar(
          ScaffoldMessenger.of(context),
          '未识别到清晰二维码，建议使用白底二维码截图或输入主机 IP[:端口] + 6 位配对码或扫码',
        );
      }
    } on UnsupportedError {
      if (mounted) {
        showConduitSnackBar(
          ScaffoldMessenger.of(context),
          '当前设备不支持相册二维码解析，请直接输入配对码',
        );
      }
    } catch (_) {
      if (mounted) {
        showConduitSnackBar(
          ScaffoldMessenger.of(context),
          '未能读取所选图片，建议使用白底二维码截图或输入主机 IP[:端口] + 6 位配对码或扫码',
        );
      }
    } finally {
      // Privacy hygiene: immediately delete the temporary cached copy created
      // by image_picker after analysis finishes.
      if (usedSystemPicker && tempPath != null && tempPath.isNotEmpty) {
        try {
          final file = File(tempPath);
          if (await file.exists()) {
            await file.delete();
          }
        } catch (_) {
          // Best-effort cleanup.
        }
      }
      if (mounted) {
        setState(() => _isAnalyzingImage = false);
      }
    }
  }

  Future<void> _toggleTorch() async {
    try {
      await _scannerController.toggleTorch();
      if (mounted) {
        setState(() => _torchEnabled = !_torchEnabled);
      }
    } catch (_) {
      if (mounted) {
        showConduitSnackBar(ScaffoldMessenger.of(context), '当前设备不支持闪光灯');
      }
    }
  }

  Widget _buildGalleryButton({bool isPrimary = false}) {
    final child = _isAnalyzingImage
        ? SizedBox(
            width: 16,
            height: 16,
            child: CircularProgressIndicator(
              strokeWidth: 2,
              color: context.palette.textPrimary,
            ),
          )
        : const Icon(Icons.photo_library_outlined, size: 18);
    final label = Text(_isAnalyzingImage ? '正在识别二维码...' : '从相册选择二维码');

    if (isPrimary) {
      return FilledButton.icon(
        key: const Key('qr_pick_gallery_fallback_button'),
        onPressed: _isAnalyzingImage ? null : _pickAndAnalyzeImage,
        icon: child,
        label: label,
      );
    }
    return FilledButton.tonalIcon(
      key: const Key('qr_pick_gallery_button'),
      onPressed: _isAnalyzingImage ? null : _pickAndAnalyzeImage,
      icon: child,
      label: label,
      style: FilledButton.styleFrom(
        backgroundColor: context.palette.surfaceElevated.withValues(alpha: 0.9),
        foregroundColor: context.palette.textPrimary,
        padding: const EdgeInsets.symmetric(horizontal: 18, vertical: 12),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      backgroundColor: context.palette.canvas,
      appBar: AppBar(
        backgroundColor: context.palette.canvas.withValues(alpha: 0.92),
        title: const Text('扫码配对'),
        actions: [
          IconButton(
            tooltip: _torchEnabled ? '关闭闪光灯' : '打开闪光灯',
            onPressed: _toggleTorch,
            icon: Icon(
              _torchEnabled ? Icons.flash_on_rounded : Icons.flash_off_rounded,
              color: _torchEnabled
                  ? context.palette.amber
                  : context.palette.textSecondary,
            ),
          ),
        ],
      ),
      body: Stack(
        children: [
          MobileScanner(
            controller: _scannerController,
            onDetect: _onDetect,
            errorBuilder: (context, error) {
              return Center(
                child: Padding(
                  padding: const EdgeInsets.all(24),
                  child: Container(
                    padding: const EdgeInsets.all(20),
                    decoration: BoxDecoration(
                      color: context.palette.surface,
                      borderRadius: BorderRadius.circular(14),
                      border: Border.all(color: context.palette.borderStrong),
                    ),
                    child: Column(
                      mainAxisSize: MainAxisSize.min,
                      children: [
                        Icon(
                          Icons.no_photography_outlined,
                          size: 40,
                          color: context.palette.amber,
                        ),
                        const SizedBox(height: 12),
                        const Text(
                          '摄像头暂不可用',
                          style: TextStyle(
                            fontSize: 16,
                            fontWeight: FontWeight.w700,
                          ),
                        ),
                        const SizedBox(height: 8),
                        Text(
                          error.errorDetails?.message?.isNotEmpty == true
                              ? error.errorDetails!.message!
                              : '可从相册选择桌面端二维码截图，或返回直接输入配对码。',
                          textAlign: TextAlign.center,
                          style: TextStyle(
                            color: context.palette.textSecondary,
                            fontSize: 13,
                            height: 1.45,
                          ),
                        ),
                        const SizedBox(height: 16),
                        _buildGalleryButton(isPrimary: true),
                        const SizedBox(height: 8),
                        TextButton(
                          onPressed: () => Navigator.of(context).pop(),
                          child: const Text('返回输入配对码'),
                        ),
                      ],
                    ),
                  ),
                ),
              );
            },
          ),

          // Centered viewfinder reticle + instruction pill
          IgnorePointer(
            child: Center(
              child: Column(
                mainAxisSize: MainAxisSize.min,
                children: [
                  Container(
                    width: 240,
                    height: 240,
                    decoration: BoxDecoration(
                      borderRadius: BorderRadius.circular(18),
                      border: Border.all(
                        color: context.palette.cyan.withValues(alpha: 0.9),
                        width: 2.2,
                      ),
                    ),
                  ),
                  const SizedBox(height: 20),
                  Container(
                    padding: const EdgeInsets.symmetric(
                      horizontal: 14,
                      vertical: 8,
                    ),
                    decoration: BoxDecoration(
                      color: context.palette.canvas.withValues(alpha: 0.92),
                      borderRadius: BorderRadius.circular(20),
                      border: Border.all(color: context.palette.borderStrong),
                    ),
                    child: Text(
                      '对准桌面端 conduit pair 二维码自动配对',
                      style: TextStyle(
                        color: context.palette.textPrimary,
                        fontSize: 12.5,
                      ),
                    ),
                  ),
                ],
              ),
            ),
          ),

          // Bottom gallery QR picker button (always accessible)
          Positioned(
            left: 0,
            right: 0,
            bottom: 32,
            child: SafeArea(
              top: false,
              child: Center(child: _buildGalleryButton()),
            ),
          ),
        ],
      ),
    );
  }
}
