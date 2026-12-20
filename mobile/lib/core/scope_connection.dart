part of 'conduit_scope.dart';

/// Binds only the winning transport and ignores frames from old generations.
extension _ScopeConnection on ConduitAppScope {
  void _handleConnected(ConduitConnection conn, HandshakeResult result) {
    _resetSnapshotState();
    for (final s in _connSubs) {
      unawaited(s.cancel());
    }
    _connSubs.clear();

    _hostAckTimer?.cancel();
    final epoch = result.hostEpoch;
    if (epoch.isNotEmpty &&
        directory.hostEpoch.isNotEmpty &&
        directory.hostEpoch != epoch) {
      _clearAllMirrors();
      link.resetHostCursorInMemory();
    }
    sessions.beginConnection(
      epoch,
      hostId: link.activeHost?.hostId ?? result.hostInfo.hostId,
      bootId: result.bootId,
    );
    final generation = ++_connectionGeneration;
    void bind<T>(Stream<T> stream, void Function(T) apply) {
      _connSubs.add(
        stream.listen((frame) {
          if (!_disposed &&
              generation == _connectionGeneration &&
              identical(conn, link.activeConnection)) {
            apply(frame);
          }
        }),
      );
    }

    bind(conn.protocolErrors, (error) {
      if (isDirectoryTooLarge(error.detailJson)) _directoryTooLarge();
    });
    bind(conn.hostDeltas, _handleHostDelta);
    bind(conn.sessionSnapshots, _handleSessionSnapshot);
    bind(conn.sessionEvents, _handleSessionEvent);
    bind(conn.replayCompletes, _handleReplayComplete);

    // Resume durable (host_epoch, after_rev) projection stream, forcing a full
    // baseline DirectorySnapshot whenever the in-memory mirror is empty.
    final resume = computeResumeCursor();
    _resumeArchived = directory.showArchived;
    _awaitingSnapshot = resume.hostEpoch.isEmpty;
    _resumeThrough = Int64(result.currentHostRev);
    unawaited(
      conn
          .sendHostResume(
            hostEpoch: resume.hostEpoch,
            afterRev: resume.afterRev,
            includeArchived: _resumeArchived,
          )
          .catchError((Object e) {
            // Disposal fails writes queued on the previous transport.
            if (generation == _connectionGeneration &&
                identical(conn, link.activeConnection)) {
              debugPrint('恢复主机进度失败: $e');
            }
          }),
    );
    unawaited(sessions.reattachAll());
    unawaited(composer.migrateLegacyDraftsOnce());
  }

  void _handleSessionSnapshot(SessionSnapshot snap) {
    final sid = snap.detail.row.sessionId;
    if (sid.isEmpty) return;
    final mirror = sessions.existingFor(sid);
    if (mirror == null) return;
    mirror.onServerDraftUpdated ??= (d) {
      if (mirror.row?.sourceReadOnly != true &&
          directory.sessionById(sid)?.sourceReadOnly != true) {
        composer.applyServerDraft(d);
      }
    };
    final watermark = sessions.applyAcceptedSnapshot(snap);
    if (watermark == null) return;
    notifications.reconcileSession(
      sid,
      throughArrival: watermark,
      inputIds: snap.detail.pendingInputs.map((q) => q.requestId).toSet(),
      approvalIds: snap.pendingApprovals.map((a) => a.approvalId).toSet(),
    );
    for (final item in snap.items) {
      if (item.kind == ItemKind.ITEM_KIND_USER_MESSAGE) {
        intents.reconcileUserMessageEvent(
          sessionId: sid,
          turnId: item.turnId,
          text: item.text,
          attachmentCount: item.attachments.length,
        );
      }
    }
    if (snap.detail.hasRow() && mirror.row != null) {
      directory.upsertSessionRow(mirror.row!);
    }
    sessions.scheduleAckAndPersist(sid, mirror.lastAckedSeq);
  }

  void _handleSessionEvent(SessionEvent event) {
    final sid = event.sessionId;
    if (sid.isEmpty) return;
    final mirror = sessions.existingFor(sid);
    if (mirror == null) return;
    mirror.onServerDraftUpdated ??= (d) {
      if (mirror.row?.sourceReadOnly != true &&
          directory.sessionById(sid)?.sourceReadOnly != true) {
        composer.applyServerDraft(d);
      }
    };
    // Full patches replace the per-session detail. Keep the prior pending
    // set as evidence of what the session stream has actually observed.
    final previous = mirror.detail;
    final res = mirror.applyEvent(event);
    if (!res.changed) return;
    // Historical inputs must not dismiss a still-current notification.
    if (!mirror.isReplaying &&
        event.hasDetailPatch() &&
        event.detailPatch.hasDetail()) {
      final detail = event.detailPatch.detail;
      notifications.resolveInputs(
        sid,
        (previous?.pendingInputs.map((q) => q.requestId).toSet() ?? <String>{})
          ..removeAll(detail.pendingInputs.map((q) => q.requestId)),
      );
    }
    if (event.hasApprovalResolved()) {
      notifications.resolveApproval(
        sid,
        event.approvalResolved.approval.approvalId,
        throughArrival: sessions.attachWatermark(sid),
      );
    }

    if (event.whichPayload() == SessionEvent_Payload.itemUpsert &&
        event.itemUpsert.item.kind == ItemKind.ITEM_KIND_USER_MESSAGE) {
      final item = event.itemUpsert.item;
      intents.reconcileUserMessageEvent(
        sessionId: sid,
        turnId: item.turnId.isNotEmpty ? item.turnId : event.turnId,
        text: item.text,
        attachmentCount: item.attachments.length,
      );
    }
    if (event.whichPayload() == SessionEvent_Payload.detailPatch &&
        event.detailPatch.hasQueue()) {
      intents.reconcileSessionEvent(sid);
    }
    sessions.scheduleAckAndPersist(sid, mirror.lastAckedSeq);
  }

  void _handleReplayComplete(ReplayComplete done) {
    final watermark = sessions.attachWatermark(done.sessionId);
    if (sessions.completeReplay(done.sessionId, done.replayToSeq)) {
      final detail = sessions.existingFor(done.sessionId)?.detail;
      if (detail != null) {
        notifications.reconcileSession(
          done.sessionId,
          throughArrival: watermark,
          inputIds: detail.pendingInputs.map((q) => q.requestId).toSet(),
        );
      }
      sessions.scheduleAckAndPersist(done.sessionId, done.replayToSeq);
    }
  }
}
