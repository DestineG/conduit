import 'package:material_ui/material_ui.dart';

import '../../gen/proto/conduit/v3/sources.pb.dart';

Future<CustomSource?> customSourceSheet(BuildContext context) {
  String path = '', label = '';
  return showModalBottomSheet<CustomSource>(
    context: context,
    isScrollControlled: true,
    builder: (ctx) => SafeArea(
      child: SingleChildScrollView(
        padding: EdgeInsets.fromLTRB(
          20,
          16,
          20,
          MediaQuery.viewInsetsOf(ctx).bottom + 16,
        ),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Text('添加自定义目录', style: Theme.of(ctx).textTheme.titleMedium),
            const Text('粘贴电脑上的绝对路径。手机文件选择器无法选择主机目录。'),
            TextField(
              key: const Key('custom_path'),
              autocorrect: false,
              enableSuggestions: false,
              onChanged: (v) => path = v.trim(),
              decoration: const InputDecoration(labelText: '主机目录'),
            ),
            TextField(
              onChanged: (v) => label = v.trim(),
              decoration: const InputDecoration(labelText: '显示名称（可选）'),
            ),
            FilledButton(
              onPressed: () {
                if (path.isNotEmpty) {
                  Navigator.pop(ctx, CustomSource(root: path, label: label));
                }
              },
              child: const Text('加入草稿'),
            ),
          ],
        ),
      ),
    ),
  );
}
