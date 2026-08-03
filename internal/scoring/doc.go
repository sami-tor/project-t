// Package scoring implements the deterministic Risk Scoring Engine for Project-T.
//
// The engine computes four evidence-backed scores for every IOC — threat,
// confidence, reputation, and evidence — and maps them to a final verdict. It is
// deterministic by design: the AI Risk Scoring Agent may refine scores within
// bounded deltas but never replaces the deterministic result. Every score is
// decomposable into its contributing evidence so analysts and downstream
// automations can trust and audit it.
//
// Architecture: this is a Layer 0 leaf package that depends only on the
// standard library. It must not import any other internal package.
//
// See docs/09-risk-scoring-engine.md for the full specification.
package scoring
