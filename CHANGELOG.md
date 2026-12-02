## v0.3.0 (Released 2026-12-02)

BREAKING CHANGES

- formats: `NewFormatter("ISO-4")` now returns an error that matches `ErrCipherRequired`. Before this change, it used a no-op cipher and produced an unencrypted ISO-4 block. Use `NewISO4` with a cipher.
- formats: OEM-1 `Encode` now returns an error for a PIN that is longer than 12 digits. Before this change, it truncated the PIN on the right and returned no error. A PIN of 4 to 12 digits gives the same PIN block as before.

For v0.1.0 and v0.2.0, see the [GitHub releases](https://github.com/moov-io/pinblock/releases).
