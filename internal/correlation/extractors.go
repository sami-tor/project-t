package correlation

// defaultConfidence is the confidence assigned to edges produced by
// deterministic extractors when no explicit confidence is provided. Deterministic
// relationships derived from authoritative evidence start high; downstream
// corroboration may boost them further via ComputeEdgeConfidence.
const defaultConfidence = 0.9

// makeEdge constructs a deterministic edge between two entity IDs with the
// given kind and source, stamping ValidFrom at the current time and leaving
// ValidTo open (nil). It is the shared builder used by every extractor so that
// all edges share a consistent shape and ID scheme. Deterministic edges start
// at defaultConfidence; downstream corroboration may boost them via
// ComputeEdgeConfidence.
func makeEdge(fromID, toID, kind, source string) Edge {
	return Edge{
		ID:         EdgeID(fromID, toID, kind),
		FromID:     fromID,
		ToID:       toID,
		Kind:       kind,
		Confidence: defaultConfidence,
		ValidFrom:  nowUTC(),
		Source:     source,
	}
}

// ExtractResolvesTo builds domain→IP "resolves_to" edges for each IP in ips,
// representing passive DNS resolution evidence. The returned edges reference
// deterministic entity IDs (domain and ip) so they upsert idempotently.
func ExtractResolvesTo(domain string, ips []string) []Edge {
	if domain == "" || len(ips) == 0 {
		return nil
	}
	fromID := EntityID(KindDomain, domain)
	edges := make([]Edge, 0, len(ips))
	for _, ip := range ips {
		if ip == "" {
			continue
		}
		edges = append(edges, makeEdge(fromID, EntityID(KindIP, ip), EdgeResolvesTo, "passive_dns"))
	}
	return edges
}

// ExtractRegisteredBy builds domain→registrar "registered_by" edges from
// WHOIS/RDAP registrar evidence.
func ExtractRegisteredBy(domain, registrar string) []Edge {
	if domain == "" || registrar == "" {
		return nil
	}
	return []Edge{
		makeEdge(EntityID(KindDomain, domain), EntityID(KindRegistrar, registrar), EdgeRegisteredBy, "whois"),
	}
}

// ExtractHostedOn builds domain→IP "hosted_on" edges annotated with the
// observed server type via the edge Source field (e.g. "shodan:nginx"). It
// represents hosting/serve evidence distinct from DNS resolution.
func ExtractHostedOn(domain, ip, serverType string) []Edge {
	if domain == "" || ip == "" {
		return nil
	}
	source := "hosting_scan"
	if serverType != "" {
		source = "hosting_scan:" + serverType
	}
	return []Edge{
		makeEdge(EntityID(KindDomain, domain), EntityID(KindIP, ip), EdgeHostedOn, source),
	}
}

// ExtractMemberOfASN builds ip→asn "member_of_asn" edges from geo/ASN provider
// evidence.
func ExtractMemberOfASN(ip, asn string) []Edge {
	if ip == "" || asn == "" {
		return nil
	}
	return []Edge{
		makeEdge(EntityID(KindIP, ip), EntityID(KindASN, asn), EdgeMemberOfASN, "asn_provider"),
	}
}

// ExtractCertSeen builds domain→cert "cert_seen" edges from certificate
// transparency log or TLS scan evidence.
func ExtractCertSeen(domain, certFingerprint string) []Edge {
	if domain == "" || certFingerprint == "" {
		return nil
	}
	return []Edge{
		makeEdge(EntityID(KindDomain, domain), EntityID(KindCert, certFingerprint), EdgeCertSeen, "ct_logs"),
	}
}

// ExtractHashesToFile builds file→hash "hashes_to" edges from file analysis
// evidence. The filename identifies the file entity and hash the digest entity.
func ExtractHashesToFile(hash, filename string) []Edge {
	if hash == "" || filename == "" {
		return nil
	}
	return []Edge{
		makeEdge(EntityID(KindFile, filename), EntityID(KindHash, hash), EdgeHashesTo, "file_analysis"),
	}
}

// ExtractMalwareFamily builds hash→malware_family "malware_family" edges from
// malware database tags.
func ExtractMalwareFamily(hash, family string) []Edge {
	if hash == "" || family == "" {
		return nil
	}
	return []Edge{
		makeEdge(EntityID(KindHash, hash), EntityID(KindMalwareFamily, family), EdgeMalwareFamily, "malware_db"),
	}
}

// ExtractSeenWith builds a bidirectional "seen_with" co-occurrence edge pair
// between two IOCs, representing that they appeared together in a feed or
// campaign. Both directions are returned so pivoting works either way.
func ExtractSeenWith(ioc1, ioc2 string) []Edge {
	if ioc1 == "" || ioc2 == "" || ioc1 == ioc2 {
		return nil
	}
	id1 := EntityID(KindIOC, ioc1)
	id2 := EntityID(KindIOC, ioc2)
	return []Edge{
		makeEdge(id1, id2, EdgeSeenWith, "co_occurrence"),
		makeEdge(id2, id1, EdgeSeenWith, "co_occurrence"),
	}
}
