//! Integration tests for `projectt_parsers`.

use projectt_parsers::{is_valid_hash, HashAlgorithm};

#[test]
fn integration_valid_hashes() {
    let cases = [
        (HashAlgorithm::Md5, "d41d8cd98f00b204e9800998ecf8427e"),
        (
            HashAlgorithm::Sha1,
            "da39a3ee5e6b4b0d3255bfef95601890afd80709",
        ),
        (
            HashAlgorithm::Sha256,
            "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
        ),
    ];
    for (algo, hash) in cases {
        assert!(is_valid_hash(hash, algo), "{algo:?} should accept {hash}");
    }
}

#[test]
fn integration_rejects_malformed() {
    assert!(!is_valid_hash("not-a-hash", HashAlgorithm::Md5));
    assert!(!is_valid_hash("", HashAlgorithm::Sha256));
    assert!(!is_valid_hash(
        "ABCDEF0123456789ABCDEF0123456789",
        HashAlgorithm::Md5
    ));
}
