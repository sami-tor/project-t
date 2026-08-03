//! Project-T high-performance parsers for IOC canonicalization.
//!
//! Phase 1: a real `is_valid_hash` function demonstrating the pattern for
//! memory-safe, zero-overhead parsing of untrusted input. Full IOC/URL/cert
//! parsers land in Phase 6 per `docs/08-normalization-engine.md` §8.2.
//!
//! # Design principles
//!
//! - **Memory safety without GC:** all parsing is safe Rust; `unsafe` is
//!   forbidden at the workspace level.
//! - **Zero-overhead:** no allocations on the hot path where possible;
//!   return borrowed or stack-allocated types.
//! - **No panics on untrusted input:** every public function returns a
//!   `Result` or `Option`; never panics on malformed data.

/// The hash algorithm of an IOC.
#[derive(Debug, Clone, Copy, PartialEq, Eq, Hash)]
pub enum HashAlgorithm {
    /// MD5 (128-bit, 32 hex chars).
    Md5,
    /// SHA-1 (160-bit, 40 hex chars).
    Sha1,
    /// SHA-256 (256-bit, 64 hex chars).
    Sha256,
}

impl HashAlgorithm {
    /// The expected hex length for this algorithm.
    #[must_use]
    pub const fn hex_len(self) -> usize {
        match self {
            Self::Md5 => 32,
            Self::Sha1 => 40,
            Self::Sha256 => 64,
        }
    }
}

/// Returns true if `s` is a valid lowercase hex string of the expected length.
///
/// This is the building block for hash IOC validation: a hash is valid iff it
/// is non-empty, consists only of `[0-9a-f]`, and matches the algorithm's
/// expected length. Uppercase hex is rejected (callers must lowercase first;
/// canonicalization is Phase 6).
///
/// # Examples
///
/// ```
/// use projectt_parsers::is_valid_hash;
/// use projectt_parsers::HashAlgorithm;
///
/// assert!(is_valid_hash("d41d8cd98f00b204e9800998ecf8427e", HashAlgorithm::Md5));
/// assert!(!is_valid_hash("D41D8CD98F00B204E9800998ECF8427E", HashAlgorithm::Md5));
/// assert!(!is_valid_hash("short", HashAlgorithm::Sha256));
/// ```
#[must_use]
pub fn is_valid_hash(s: &str, algorithm: HashAlgorithm) -> bool {
    if s.len() != algorithm.hex_len() {
        return false;
    }
    s.bytes()
        .all(|b| b.is_ascii_hexdigit() && !b.is_ascii_uppercase())
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn valid_md5() {
        assert!(is_valid_hash(
            "d41d8cd98f00b204e9800998ecf8427e",
            HashAlgorithm::Md5
        ));
    }

    #[test]
    fn valid_sha1() {
        assert!(is_valid_hash(
            "da39a3ee5e6b4b0d3255bfef95601890afd80709",
            HashAlgorithm::Sha1
        ));
    }

    #[test]
    fn valid_sha256() {
        assert!(is_valid_hash(
            "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
            HashAlgorithm::Sha256
        ));
    }

    #[test]
    fn rejects_uppercase() {
        assert!(!is_valid_hash(
            "D41D8CD98F00B204E9800998ECF8427E",
            HashAlgorithm::Md5
        ));
    }

    #[test]
    fn rejects_wrong_length() {
        assert!(!is_valid_hash("short", HashAlgorithm::Sha256));
        assert!(!is_valid_hash(
            "toolongforanmd5hashxxxxxxxxxx",
            HashAlgorithm::Md5
        ));
    }

    #[test]
    fn rejects_non_hex() {
        assert!(!is_valid_hash(
            "z41d8cd98f00b204e9800998ecf8427e",
            HashAlgorithm::Md5
        ));
    }

    #[test]
    fn rejects_empty() {
        assert!(!is_valid_hash("", HashAlgorithm::Md5));
    }

    #[test]
    fn hex_len_is_correct() {
        assert_eq!(HashAlgorithm::Md5.hex_len(), 32);
        assert_eq!(HashAlgorithm::Sha1.hex_len(), 40);
        assert_eq!(HashAlgorithm::Sha256.hex_len(), 64);
    }
}
