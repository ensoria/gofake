# Changelog

## v0.0.10

### Changed

- **Breaking**. Moved 25 locale-specific generation methods to typed generators for `ja_JP` and `en_US`. Use the typed Faker for a fixed locale or retrieve the feature from a common Faker. Custom providers can expose the same features by supplying the required data.
- **Breaking**. Provider callbacks receive a value exposing the generation methods through interfaces. Update callbacks that assert concrete generator types to assert the methods they use.
- **Breaking**. Faker constructors accept variadic options. Wrap constructor calls in a closure when assigning them to function values with the previous signature.
- Faker and standalone core generators capture the default logger at construction.
- See the [English migration guide](docs/migration/v0.0.9-to-v0.0.10.md) or the [Japanese migration guide](docs/migration/v0.0.9-to-v0.0.10.ja.md) for method mappings and encli seeder migration.

### Added

- Added `CreateJapanese`, `CreateUS`, and their seeded variants.
- Added `WithLogger` to override the logger for one Faker and `WithRenderErrorHandler` to receive synchronous template parse and execution errors. Failed renders discard partial output and return an empty string.

### Fixed

- `TimeRange` returns the given start time when both bounds represent the same instant.
- `DurationTo` accepts the maximum `time.Duration`. `DurationRange`, `IntBt`, `Int32Bt`, and `Int64Bt` support the full range of their types.
- `LocalIPv4` includes both endpoints of custom IPv4 ranges, including ranges that cross the signed 32-bit boundary.
- `AlphaRange`, `Slug`, and `ConvertToAnySlice` handle size calculations that exceed the bounds of `int`.
- `Image.Binary`, `Image.Object`, and `Image.Base64` return an error for negative dimensions.
- `Payment.IBAN` validates custom format parts and the total BBAN length before expanding the format. It returns an empty string on validation failure.

## v0.0.9

### Changed

- **Breaking** — Access generators through methods on `*faker.Faker`, for example `f.Person().Name()` and `f.Num().IntBt(1, 10)`. See the [English migration guide](docs/migration/v0.0.8-to-v0.0.9.md) or the [Japanese migration guide](docs/migration/v0.0.8-to-v0.0.9.ja.md) for the full field mapping and changes to client code.
- **Breaking** — The minimum Go version is now 1.26.4, up from 1.24.2.

### Removed

- **Breaking** — The exported `Faker.Rand` field has been removed. Use the six primitive generator accessors, or construct a standalone `core.Rand` for a custom random source.

### Added

- Added German (`de_DE`), British English (`en_GB`), French (`fr_FR`), Canadian English (`en_CA`) and Indian English (`en_IN`) providers for names, addresses, companies, job titles and domestic phone numbers.

### Fixed

- `Company().EIN()` returns an empty string when the locale has no U.S. EIN prefixes. It no longer generates a leading hyphen followed by seven digits or advances the random source in that case.
- Requests for unsupported full kana names now return an empty string without advancing the random source. Previously a missing kana callback could panic. A configured logger receives one warning for each unsupported EIN or full kana name request.
- Internet generators remove straight and curly apostrophes from surname-derived domains in domain names, email addresses, and URLs.
