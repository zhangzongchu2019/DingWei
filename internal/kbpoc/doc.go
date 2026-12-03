// Package kbpoc implements the isolated knowledge-base K1 ingestion boundary.
// It is not registered with datad, Hub, Console, helper or an HTTP service.
// Only a trusted local sandbox preparer supplies immutable local Git clones and
// explicit metadata. LoadCurrent is local inspection, not user authorization.
// K2 query, authorization and audit adapters are intentionally separate.
package kbpoc
