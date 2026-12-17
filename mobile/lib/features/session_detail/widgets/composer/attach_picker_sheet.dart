import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';

import '../../../../theme/conduit_theme.dart';
import '../../../../widgets/conduit_sheet.dart';

Future<String?> showAttachPickerSheet(BuildContext context) {
  var picked = false;
  return showModalBottomSheet<String>(
    context: context,
    isScrollControlled: true,
    builder: (ctx) {
      Widget tile(String value, IconData icon, String title, String hint) =>
          Material(
            color: ConduitColors.surfaceElevated,
            shape: RoundedRectangleBorder(
              borderRadius: BorderRadius.circular(14),
              side: const BorderSide(color: ConduitColors.border),
            ),
            clipBehavior: Clip.antiAlias,
            child: InkWell(
              key: Key('attach_pick_$value'),
              onTap: () {
                if (picked) return;
                picked = true;
                HapticFeedback.selectionClick();
                Navigator.pop(ctx, value);
              },
              child: Container(
                width: double.infinity,
                constraints: const BoxConstraints(minHeight: 92),
                padding: const EdgeInsets.all(12),
                child: Column(
                  children: [
                    CircleAvatar(
                      radius: 18,
                      backgroundColor: ConduitColors.surfaceHover,
                      child: Icon(
                        icon,
                        size: 20,
                        color: ConduitColors.textPrimary,
                      ),
                    ),
                    const SizedBox(height: 8),
                    Text(title),
                    Text(
                      hint,
                      style: const TextStyle(
                        fontSize: 11,
                        color: ConduitColors.textMuted,
                      ),
                    ),
                  ],
                ),
              ),
            ),
          );
      return ConduitSheetFrame(
        header: const Row(
          children: [
            Text(
              '添加附件',
              style: TextStyle(fontWeight: FontWeight.w600, fontSize: 16),
            ),
          ],
        ),
        child: SingleChildScrollView(
          padding: const EdgeInsets.all(16),
          child: LayoutBuilder(
            builder: (context, bounds) {
              final images = tile(
                'images',
                Icons.photo_library_outlined,
                '相册图片',
                '支持多选',
              );
              final files = tile(
                'files',
                Icons.description_outlined,
                '本地文件',
                '代码、文档或日志',
              );
              return bounds.maxWidth < 280 ||
                      MediaQuery.textScalerOf(context).scale(1) > 1.5
                  ? Column(
                      children: [images, const SizedBox(height: 10), files],
                    )
                  : Row(
                      children: [
                        Expanded(child: images),
                        const SizedBox(width: 10),
                        Expanded(child: files),
                      ],
                    );
            },
          ),
        ),
      );
    },
  );
}
