# Local SQLite driver source

This directory contains the complete 1,323-file `modernc.org/sqlite` v1.34.1 module archive, verified through the Go module checksum database. The archive h1 is `h1:u3Yi6M0N8t9yKRDwhXcyp1eS5/ErhPTBggxWFuR6Hfk=` and its Go VCS origin is `https://gitlab.com/cznic/sqlite`, tag `v1.34.1`, commit `8406fdaa4d6a65a3d8e27e32891d6307083e4c86`.

All upstream module files are retained, including the original AUTHORS and CONTRIBUTORS files, testdata, generated C sources, and embedded databases. The only upstream source files changed for the pinned Go 1.22.2 toolchain are `sqlite.go` and `func_test.go`, carrying the separately reviewed !86 and !81 fixes; the `tt.Context()` compatibility adaptation is in `func_test.go`. `UPSTREAM-SOURCE.md` is the repository's additional provenance note and is not part of the upstream archive.

The original `LICENSE` and `SQLITE-LICENSE` files are kept byte-for-byte. This note records provenance and file handling; it is not a legal assessment.
