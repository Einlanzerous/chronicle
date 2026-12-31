//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//
// @dart=2.18

// ignore_for_file: unused_element, unused_import
// ignore_for_file: always_put_required_named_parameters_first
// ignore_for_file: constant_identifier_names
// ignore_for_file: lines_longer_than_80_chars

part of openapi.api;

class DeviceTranscriptRequest {
  /// Returns a new [DeviceTranscriptRequest] instance.
  DeviceTranscriptRequest({
    required this.engine,
    required this.model,
    required this.partial,
    required this.text,
    this.segments = const [],
  });

  /// The engine that ran on the phone. One value per engine a phone can run. The server maps it to the runner it stores. 
  DeviceTranscriptRequestEngineEnum engine;

  /// The bare model name, as the engine reports it — `base.en`.
  String model;

  /// The phone's own statement that its run did not finish.
  bool partial;

  /// May be empty, which says there was no speech.
  String text;

  /// The spans of speech, in order. May be empty. Stored as sent.
  List<TranscriptSegment> segments;

  @override
  bool operator ==(Object other) => identical(this, other) || other is DeviceTranscriptRequest &&
    other.engine == engine &&
    other.model == model &&
    other.partial == partial &&
    other.text == text &&
    _deepEquality.equals(other.segments, segments);

  @override
  int get hashCode =>
    // ignore: unnecessary_parenthesis
    (engine.hashCode) +
    (model.hashCode) +
    (partial.hashCode) +
    (text.hashCode) +
    (segments.hashCode);

  @override
  String toString() => 'DeviceTranscriptRequest[engine=$engine, model=$model, partial=$partial, text=$text, segments=$segments]';

  Map<String, dynamic> toJson() {
    final json = <String, dynamic>{};
      json[r'engine'] = this.engine;
      json[r'model'] = this.model;
      json[r'partial'] = this.partial;
      json[r'text'] = this.text;
      json[r'segments'] = this.segments;
    return json;
  }

  /// Returns a new [DeviceTranscriptRequest] instance and imports its values from
  /// [value] if it's a [Map], null otherwise.
  // ignore: prefer_constructors_over_static_methods
  static DeviceTranscriptRequest? fromJson(dynamic value) {
    if (value is Map) {
      final json = value.cast<String, dynamic>();

      // Ensure that the map contains the required keys.
      // Note 1: the values aren't checked for validity beyond being non-null.
      // Note 2: this code is stripped in release mode!
      assert(() {
        assert(json.containsKey(r'engine'), 'Required key "DeviceTranscriptRequest[engine]" is missing from JSON.');
        assert(json[r'engine'] != null, 'Required key "DeviceTranscriptRequest[engine]" has a null value in JSON.');
        assert(json.containsKey(r'model'), 'Required key "DeviceTranscriptRequest[model]" is missing from JSON.');
        assert(json[r'model'] != null, 'Required key "DeviceTranscriptRequest[model]" has a null value in JSON.');
        assert(json.containsKey(r'partial'), 'Required key "DeviceTranscriptRequest[partial]" is missing from JSON.');
        assert(json[r'partial'] != null, 'Required key "DeviceTranscriptRequest[partial]" has a null value in JSON.');
        assert(json.containsKey(r'text'), 'Required key "DeviceTranscriptRequest[text]" is missing from JSON.');
        assert(json[r'text'] != null, 'Required key "DeviceTranscriptRequest[text]" has a null value in JSON.');
        assert(json.containsKey(r'segments'), 'Required key "DeviceTranscriptRequest[segments]" is missing from JSON.');
        assert(json[r'segments'] != null, 'Required key "DeviceTranscriptRequest[segments]" has a null value in JSON.');
        return true;
      }());

      return DeviceTranscriptRequest(
        engine: DeviceTranscriptRequestEngineEnum.fromJson(json[r'engine'])!,
        model: mapValueOfType<String>(json, r'model')!,
        partial: mapValueOfType<bool>(json, r'partial')!,
        text: mapValueOfType<String>(json, r'text')!,
        segments: TranscriptSegment.listFromJson(json[r'segments']),
      );
    }
    return null;
  }

  static List<DeviceTranscriptRequest> listFromJson(dynamic json, {bool growable = false,}) {
    final result = <DeviceTranscriptRequest>[];
    if (json is List && json.isNotEmpty) {
      for (final row in json) {
        final value = DeviceTranscriptRequest.fromJson(row);
        if (value != null) {
          result.add(value);
        }
      }
    }
    return result.toList(growable: growable);
  }

  static Map<String, DeviceTranscriptRequest> mapFromJson(dynamic json) {
    final map = <String, DeviceTranscriptRequest>{};
    if (json is Map && json.isNotEmpty) {
      json = json.cast<String, dynamic>(); // ignore: parameter_assignments
      for (final entry in json.entries) {
        final value = DeviceTranscriptRequest.fromJson(entry.value);
        if (value != null) {
          map[entry.key] = value;
        }
      }
    }
    return map;
  }

  // maps a json object with a list of DeviceTranscriptRequest-objects as value to a dart map
  static Map<String, List<DeviceTranscriptRequest>> mapListFromJson(dynamic json, {bool growable = false,}) {
    final map = <String, List<DeviceTranscriptRequest>>{};
    if (json is Map && json.isNotEmpty) {
      // ignore: parameter_assignments
      json = json.cast<String, dynamic>();
      for (final entry in json.entries) {
        map[entry.key] = DeviceTranscriptRequest.listFromJson(entry.value, growable: growable,);
      }
    }
    return map;
  }

  /// The list of required keys that must be present in a JSON.
  static const requiredKeys = <String>{
    'engine',
    'model',
    'partial',
    'text',
    'segments',
  };
}

/// The engine that ran on the phone. One value per engine a phone can run. The server maps it to the runner it stores. 
class DeviceTranscriptRequestEngineEnum {
  /// Instantiate a new enum with the provided [value].
  const DeviceTranscriptRequestEngineEnum._(this.value);

  /// The underlying value of this enum member.
  final String value;

  @override
  String toString() => value;

  String toJson() => value;

  static const whisperCppAndroid = DeviceTranscriptRequestEngineEnum._(r'whisper_cpp_android');

  /// List of all possible values in this [enum][DeviceTranscriptRequestEngineEnum].
  static const values = <DeviceTranscriptRequestEngineEnum>[
    whisperCppAndroid,
  ];

  static DeviceTranscriptRequestEngineEnum? fromJson(dynamic value) => DeviceTranscriptRequestEngineEnumTypeTransformer().decode(value);

  static List<DeviceTranscriptRequestEngineEnum> listFromJson(dynamic json, {bool growable = false,}) {
    final result = <DeviceTranscriptRequestEngineEnum>[];
    if (json is List && json.isNotEmpty) {
      for (final row in json) {
        final value = DeviceTranscriptRequestEngineEnum.fromJson(row);
        if (value != null) {
          result.add(value);
        }
      }
    }
    return result.toList(growable: growable);
  }
}

/// Transformation class that can [encode] an instance of [DeviceTranscriptRequestEngineEnum] to String,
/// and [decode] dynamic data back to [DeviceTranscriptRequestEngineEnum].
class DeviceTranscriptRequestEngineEnumTypeTransformer {
  factory DeviceTranscriptRequestEngineEnumTypeTransformer() => _instance ??= const DeviceTranscriptRequestEngineEnumTypeTransformer._();

  const DeviceTranscriptRequestEngineEnumTypeTransformer._();

  String encode(DeviceTranscriptRequestEngineEnum data) => data.value;

  /// Decodes a [dynamic value][data] to a DeviceTranscriptRequestEngineEnum.
  ///
  /// If [allowNull] is true and the [dynamic value][data] cannot be decoded successfully,
  /// then null is returned. However, if [allowNull] is false and the [dynamic value][data]
  /// cannot be decoded successfully, then an [UnimplementedError] is thrown.
  ///
  /// The [allowNull] is very handy when an API changes and a new enum value is added or removed,
  /// and users are still using an old app with the old code.
  DeviceTranscriptRequestEngineEnum? decode(dynamic data, {bool allowNull = true}) {
    if (data != null) {
      switch (data) {
        case r'whisper_cpp_android': return DeviceTranscriptRequestEngineEnum.whisperCppAndroid;
        default:
          if (!allowNull) {
            throw ArgumentError('Unknown enum value to decode: $data');
          }
      }
    }
    return null;
  }

  /// Singleton [DeviceTranscriptRequestEngineEnumTypeTransformer] instance.
  static DeviceTranscriptRequestEngineEnumTypeTransformer? _instance;
}


