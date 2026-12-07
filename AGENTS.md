# AGENTS.md

## Compatibility policy

- While the major version is `0`, breaking changes are allowed. Do not prioritize backward compatibility during this period.

## Identifier naming

- Use the full terms from the [ECHONET Lite glossary](GLOSSARY.md) when naming identifiers. For example, use `deviceObject` for “Device Object” in a Go variable name.

## Device support

- Implement ECHONET Lite class and property support in `internal/echonetlite`.
- Expose device metrics in `internal/collector`.
- Wire new device classes into discovery, collector registration, and startup in `main.go`.

## ECHONET Lite property reads

- Use the ECHONET Lite MRA property `shortName` for Go identifiers that name a property, including EPC constants, decoded fields, types, variables, and decode functions.
- Use MRA `propertyName.en` when naming a property in comments.
- Treat requested EPCs as required unless documented as optional.
- Return an error for the entire read if a required property is missing or cannot be decoded.

## Prometheus metrics

- Use `echonetlite_<device_class>_<device_object_property>` as the base for class-specific metric names.
- Use the full ECHONET Lite MRA `shortName` of the device class in `snake_case` for `<device_class>`, as in `instantaneousWaterHeater` → `instantaneous_water_heater`.
- Use `echonetlite_device_<device_object_property>` for superclass metrics. Label those series with `host`, `eoj`, and `device_class`, using the same `<device_class>` value as in class-specific metric names.
- Use the ECHONET Lite MRA `shortName` of the device object property in `snake_case` for `<device_object_property>`.
- Omit `instantaneous` and `cumulative` only from `<device_object_property>` when they describe the reading.
- Append a Prometheus base-unit suffix to metrics with units, such as `_watts`, `_joules`, `_celsius`, or `_cubic_meters`.
- Omit the unit suffix for dimensionless states.
- Export instantaneous readings as gauges.
- Export cumulative readings as counters.
- End counter names with `_total` after any unit suffix, as in `echonetlite_watt_hour_meter_electric_energy_joules_total` for `wattHourMeter` / `cumulativeElectricEnergy`.
- For device metrics, use the ECHONET Lite MRA `propertyName.en` followed by a period and ` EPC=0xNN` as the Prometheus `HELP` text. Use two uppercase hexadecimal digits for the EPC.
- Export raw ECHONET Lite enumeration codes as numeric samples. For enumerated device metrics, insert ` values={...}` before the EPC. Use a compact JSON object with exported sample values as decimal keys and MRA `descriptions.en` as values. For MRA ranges, use inclusive decimal range keys such as `"10...19"`.
- By default, export one time series per device object instance and property.
- Export static device metadata as labels on the single `echonetlite_device_info` gauge with value `1`. Its `HELP` text lists the EPCs represented by its labels. Do not use MRA property values as labels on other metrics.
