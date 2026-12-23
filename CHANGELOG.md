## Unreleased

## v0.3.1 (Released 2026-12-22)

BREAKING CHANGES

- formats: ISO-0, ISO-3, ANSI X9.8, ECI-1, VISA-1 and VISA-4 `Encode` and `Decode` now return an error when `account` has a character that is not a decimal digit anywhere in it. Before this change, only the 12 digits used in the PAN field were checked, so a value such as `ab5432101234567891` was accepted. A numeric `account` gives the same result as before.

## v0.3.0 (Released 2026-12-02)

BREAKING CHANGES

- formats: `NewFormatter("ISO-4")` now returns an error that matches `ErrCipherRequired`. Before this change, it used a no-op cipher and produced an unencrypted ISO-4 block. Use `NewISO4` with a cipher.
- formats: OEM-1 `Encode` now returns an error for a PIN that is longer than 12 digits. Before this change, it truncated the PIN on the right and returned no error. A PIN of 4 to 12 digits gives the same PIN block as before.

For v0.1.0 and v0.2.0, see the [GitHub releases](https://github.com/moov-io/pinblock/releases).
