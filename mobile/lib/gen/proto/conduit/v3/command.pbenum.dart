// This is a generated file - do not edit.
//
// Generated from conduit/v3/command.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:core' as $core;

import 'package:protobuf/protobuf.dart' as $pb;

/// SubmitInputMode expresses the user's explicit submission intent; the gateway actor atomically
/// arbitrates execution vs queueing instead of clients guessing busy/idle state.
class SubmitInputMode extends $pb.ProtobufEnum {
  static const SubmitInputMode SUBMIT_INPUT_MODE_UNSPECIFIED =
      SubmitInputMode._(
          0, _omitEnumNames ? '' : 'SUBMIT_INPUT_MODE_UNSPECIFIED');

  /// Dispatch immediately if session is IDLE and settled; otherwise atomically append to queue.
  static const SubmitInputMode SUBMIT_INPUT_MODE_AUTO =
      SubmitInputMode._(1, _omitEnumNames ? '' : 'SUBMIT_INPUT_MODE_AUTO');

  /// Always append to queue even when currently IDLE (or paused).
  static const SubmitInputMode SUBMIT_INPUT_MODE_ENQUEUE =
      SubmitInputMode._(2, _omitEnumNames ? '' : 'SUBMIT_INPUT_MODE_ENQUEUE');

  /// Inject mid-turn guidance into an active turn (requires capabilities.steer == true).
  static const SubmitInputMode SUBMIT_INPUT_MODE_STEER =
      SubmitInputMode._(3, _omitEnumNames ? '' : 'SUBMIT_INPUT_MODE_STEER');

  /// Interrupt active turn and dispatch this input next.
  static const SubmitInputMode SUBMIT_INPUT_MODE_INTERRUPT_AND_SEND =
      SubmitInputMode._(
          4, _omitEnumNames ? '' : 'SUBMIT_INPUT_MODE_INTERRUPT_AND_SEND');

  /// Explicit user override bypassing polite subagent/queue-paused waits when foreground slot is free.
  static const SubmitInputMode SUBMIT_INPUT_MODE_DISPATCH_NOW =
      SubmitInputMode._(
          5, _omitEnumNames ? '' : 'SUBMIT_INPUT_MODE_DISPATCH_NOW');

  static const $core.List<SubmitInputMode> values = <SubmitInputMode>[
    SUBMIT_INPUT_MODE_UNSPECIFIED,
    SUBMIT_INPUT_MODE_AUTO,
    SUBMIT_INPUT_MODE_ENQUEUE,
    SUBMIT_INPUT_MODE_STEER,
    SUBMIT_INPUT_MODE_INTERRUPT_AND_SEND,
    SUBMIT_INPUT_MODE_DISPATCH_NOW,
  ];

  static final $core.List<SubmitInputMode?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 5);
  static SubmitInputMode? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const SubmitInputMode._(super.value, super.name);
}

/// SubmitDisposition reports the authoritative atomic outcome of SubmitInput.
class SubmitDisposition extends $pb.ProtobufEnum {
  static const SubmitDisposition SUBMIT_DISPOSITION_UNSPECIFIED =
      SubmitDisposition._(
          0, _omitEnumNames ? '' : 'SUBMIT_DISPOSITION_UNSPECIFIED');
  static const SubmitDisposition SUBMIT_DISPOSITION_DISPATCHING =
      SubmitDisposition._(
          1, _omitEnumNames ? '' : 'SUBMIT_DISPOSITION_DISPATCHING');
  static const SubmitDisposition SUBMIT_DISPOSITION_QUEUED =
      SubmitDisposition._(2, _omitEnumNames ? '' : 'SUBMIT_DISPOSITION_QUEUED');
  static const SubmitDisposition SUBMIT_DISPOSITION_STEERED =
      SubmitDisposition._(
          3, _omitEnumNames ? '' : 'SUBMIT_DISPOSITION_STEERED');
  static const SubmitDisposition SUBMIT_DISPOSITION_REJECTED =
      SubmitDisposition._(
          4, _omitEnumNames ? '' : 'SUBMIT_DISPOSITION_REJECTED');
  static const SubmitDisposition SUBMIT_DISPOSITION_INPUT_ANSWERED =
      SubmitDisposition._(
          5, _omitEnumNames ? '' : 'SUBMIT_DISPOSITION_INPUT_ANSWERED');

  static const $core.List<SubmitDisposition> values = <SubmitDisposition>[
    SUBMIT_DISPOSITION_UNSPECIFIED,
    SUBMIT_DISPOSITION_DISPATCHING,
    SUBMIT_DISPOSITION_QUEUED,
    SUBMIT_DISPOSITION_STEERED,
    SUBMIT_DISPOSITION_REJECTED,
    SUBMIT_DISPOSITION_INPUT_ANSWERED,
  ];

  static final $core.List<SubmitDisposition?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 5);
  static SubmitDisposition? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const SubmitDisposition._(super.value, super.name);
}

/// DispatchConfirmAction resolves a QueueItem stuck in NEEDS_CONFIRM after an unclean gateway crash.
class DispatchConfirmAction extends $pb.ProtobufEnum {
  static const DispatchConfirmAction DISPATCH_CONFIRM_ACTION_UNSPECIFIED =
      DispatchConfirmAction._(
          0, _omitEnumNames ? '' : 'DISPATCH_CONFIRM_ACTION_UNSPECIFIED');
  static const DispatchConfirmAction DISPATCH_CONFIRM_ACTION_RESEND =
      DispatchConfirmAction._(
          1, _omitEnumNames ? '' : 'DISPATCH_CONFIRM_ACTION_RESEND');
  static const DispatchConfirmAction DISPATCH_CONFIRM_ACTION_DISCARD =
      DispatchConfirmAction._(
          2, _omitEnumNames ? '' : 'DISPATCH_CONFIRM_ACTION_DISCARD');

  static const $core.List<DispatchConfirmAction> values =
      <DispatchConfirmAction>[
    DISPATCH_CONFIRM_ACTION_UNSPECIFIED,
    DISPATCH_CONFIRM_ACTION_RESEND,
    DISPATCH_CONFIRM_ACTION_DISCARD,
  ];

  static final $core.List<DispatchConfirmAction?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 2);
  static DispatchConfirmAction? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const DispatchConfirmAction._(super.value, super.name);
}

const $core.bool _omitEnumNames =
    $core.bool.fromEnvironment('protobuf.omit_enum_names');
