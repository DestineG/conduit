import 'package:flutter/foundation.dart';

import '../../gen/proto/conduit/v3/event.pb.dart';

class SummaryMirror extends ChangeNotifier {
  HostSummary? _summary;

  HostSummary? get summary => _summary;

  void applySummary(HostSummary summary) {
    _summary = summary.deepCopy();
    notifyListeners();
  }

  void clear() {
    if (_summary == null) return;
    _summary = null;
    notifyListeners();
  }
}
