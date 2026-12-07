# AGENTS.md

## Compatibility policy

- While the major version is `0`, breaking changes are allowed. Do not prioritize backward compatibility during this period.

## Identifier naming

- Use the full terms from the [ECHONET Lite glossary](GLOSSARY.md) when naming identifiers. For example, use `deviceObject` for “Device Object” in a Go variable name.

## Device support

- Implement ECHONET Lite class and property support in `internal/echonetlite`.
- Expose device object metrics in `internal/collector`.
- Wire new classes into discovery, collector registration, and startup in `main.go`.

## ECHONET Lite property reads

- Use the ECHONET Lite MRA property `shortName` for Go identifiers that name a property, including EPC constants, decoded fields, types, variables, and decode functions.
- Use MRA `propertyName.en` when naming a property in comments.
- Treat requested EPCs as required unless documented as optional.
- Return an error for the entire read if a required property is missing or cannot be decoded.

## Prometheus metrics

- Follow the conventions for metric names, types, and `HELP` text enforced by the [MRA metric convention tests](internal/collector/metric_conventions_test.go).
- Use `echonetlite_device_<device_object_property>` for superclass metrics. Label those series with `host`, `eoj`, and `class`, using the same MRA class `shortName` in `snake_case` as in class-specific metric names.
- Append a Prometheus base-unit suffix to metrics with units, such as `_watts`, `_joules`, `_celsius`, or `_cubic_meters`.
- Omit the unit suffix for dimensionless states.
- Export raw ECHONET Lite enumeration codes as numeric samples.
- By default, export one time series per device object instance and property.
- Export static device object metadata as labels on the single `echonetlite_device_info` gauge with value `1`. Its `HELP` text lists the EPCs represented by its labels. Do not use MRA property values as labels on other metrics.
