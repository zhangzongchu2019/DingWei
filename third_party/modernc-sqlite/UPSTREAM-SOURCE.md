# Local SQLite driver source

This directory is the source for `modernc.org/sqlite` v1.34.1, fetched and verified through the Go module checksum database. It is used through the repository-local `replace` in the root `go.mod` so the two narrowly scoped upstream interrupt/Rows fixes can be reviewed and built with the repository's pinned Go 1.22.2 toolchain.

The original BSD-style `LICENSE` and SQLite license notice are retained. Upstream `AUTHORS` and `CONTRIBUTORS` files are intentionally not copied.

Upstream test data, logs and author e-mail addresses are omitted as well. They are not needed to build the package.
