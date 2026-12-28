## Why

Using the exact minimum Go version for release builds left standard library
security patches out of the binaries. Version 3.2.0 ships the connection editor
and first-use host verification with additional release checks.

## What Changes

Use the latest patch of the supported Go series in CI. Scan the source and all five
release executables before tagging and align package metadata with version 3.2.0.

## Capabilities

### Modified Capabilities

- `distribution` checks the actual release executables for known vulnerabilities.

## Impact

A scan finding or scanner failure stops publication. The module path and source
build minimum stay the same.
