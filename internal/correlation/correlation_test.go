package correlation

import (
	"testing"
)

func TestEntityID(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		kind  string
		value string
		want  string
	}{
		{"domain", KindDomain, "example.com", "domain:example.com"},
		{"ip", KindIP, "1.2.3.4", "ip:1.2.3.4"},
		{"empty value", KindDomain, "", "domain:"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := EntityID(tc.kind, tc.value); got != tc.want {
				t.Fatalf("EntityID(%q, %q) = %q, want %q", tc.kind, tc.value, got, tc.want)
			}
		})
	}
}

func TestEdgeID(t *testing.T) {
	t.Parallel()
	got := EdgeID("domain:example.com", "ip:1.2.3.4", EdgeResolvesTo)
	want := "domain:example.com:ip:1.2.3.4:resolves_to"
	if got != want {
		t.Fatalf("EdgeID = %q, want %q", got, want)
	}
}

func TestStableID(t *testing.T) {
	t.Parallel()
	a := StableID([]string{"domain:a.com", "domain:b.com"})
	b := StableID([]string{"domain:b.com", "domain:a.com"})
	if a != b {
		t.Fatalf("StableID is not order-independent: %q != %q", a, b)
	}
	if a == StableID([]string{"domain:a.com", "domain:c.com"}) {
		t.Fatalf("StableID collided for distinct member sets")
	}
}

func TestExtractResolvesTo(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		domain string
		ips    []string
		want   int
	}{
		{"single ip", "example.com", []string{"1.2.3.4"}, 1},
		{"multiple ips", "example.com", []string{"1.2.3.4", "5.6.7.8"}, 2},
		{"empty domain", "", []string{"1.2.3.4"}, 0},
		{"empty ips", "example.com", nil, 0},
		{"skips empty ip", "example.com", []string{"1.2.3.4", ""}, 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			edges := ExtractResolvesTo(tc.domain, tc.ips)
			if len(edges) != tc.want {
				t.Fatalf("ExtractResolvesTo returned %d edges, want %d", len(edges), tc.want)
			}
			for _, e := range edges {
				if e.Kind != EdgeResolvesTo {
					t.Errorf("edge kind = %q, want %q", e.Kind, EdgeResolvesTo)
				}
				if e.ValidFrom.IsZero() {
					t.Errorf("edge ValidFrom is zero, want a timestamp")
				}
			}
		})
	}
}

func TestExtractRegisteredBy(t *testing.T) {
	t.Parallel()
	edges := ExtractRegisteredBy("example.com", "Example Registrar")
	if len(edges) != 1 {
		t.Fatalf("expected 1 edge, got %d", len(edges))
	}
	e := edges[0]
	if e.Kind != EdgeRegisteredBy {
		t.Errorf("kind = %q, want %q", e.Kind, EdgeRegisteredBy)
	}
	if e.FromID != EntityID(KindDomain, "example.com") {
		t.Errorf("FromID = %q", e.FromID)
	}
	if e.ToID != EntityID(KindRegistrar, "Example Registrar") {
		t.Errorf("ToID = %q", e.ToID)
	}
	if ExtractRegisteredBy("", "x") != nil || ExtractRegisteredBy("x", "") != nil {
		t.Errorf("expected nil for empty inputs")
	}
}

func TestExtractHostedOn(t *testing.T) {
	t.Parallel()
	edges := ExtractHostedOn("example.com", "1.2.3.4", "nginx")
	if len(edges) != 1 {
		t.Fatalf("expected 1 edge, got %d", len(edges))
	}
	if edges[0].Kind != EdgeHostedOn {
		t.Errorf("kind = %q, want %q", edges[0].Kind, EdgeHostedOn)
	}
	if edges[0].Source != "hosting_scan:nginx" {
		t.Errorf("source = %q, want hosting_scan:nginx", edges[0].Source)
	}
	if ExtractHostedOn("", "1.2.3.4", "") != nil || ExtractHostedOn("x", "", "") != nil {
		t.Errorf("expected nil for empty inputs")
	}
}

func TestExtractMemberOfASN(t *testing.T) {
	t.Parallel()
	edges := ExtractMemberOfASN("1.2.3.4", "AS123")
	if len(edges) != 1 {
		t.Fatalf("expected 1 edge, got %d", len(edges))
	}
	if edges[0].Kind != EdgeMemberOfASN {
		t.Errorf("kind = %q, want %q", edges[0].Kind, EdgeMemberOfASN)
	}
	if ExtractMemberOfASN("", "AS123") != nil || ExtractMemberOfASN("1.2.3.4", "") != nil {
		t.Errorf("expected nil for empty inputs")
	}
}

func TestExtractCertSeen(t *testing.T) {
	t.Parallel()
	edges := ExtractCertSeen("example.com", "ab:cd:ef")
	if len(edges) != 1 {
		t.Fatalf("expected 1 edge, got %d", len(edges))
	}
	if edges[0].Kind != EdgeCertSeen {
		t.Errorf("kind = %q, want %q", edges[0].Kind, EdgeCertSeen)
	}
	if ExtractCertSeen("", "ab") != nil || ExtractCertSeen("x", "") != nil {
		t.Errorf("expected nil for empty inputs")
	}
}

func TestExtractHashesToFile(t *testing.T) {
	t.Parallel()
	edges := ExtractHashesToFile("deadbeef", "malware.exe")
	if len(edges) != 1 {
		t.Fatalf("expected 1 edge, got %d", len(edges))
	}
	if edges[0].Kind != EdgeHashesTo {
		t.Errorf("kind = %q, want %q", edges[0].Kind, EdgeHashesTo)
	}
	if edges[0].FromID != EntityID(KindFile, "malware.exe") {
		t.Errorf("FromID = %q", edges[0].FromID)
	}
	if edges[0].ToID != EntityID(KindHash, "deadbeef") {
		t.Errorf("ToID = %q", edges[0].ToID)
	}
}

func TestExtractMalwareFamily(t *testing.T) {
	t.Parallel()
	edges := ExtractMalwareFamily("deadbeef", "Emotet")
	if len(edges) != 1 {
		t.Fatalf("expected 1 edge, got %d", len(edges))
	}
	if edges[0].Kind != EdgeMalwareFamily {
		t.Errorf("kind = %q, want %q", edges[0].Kind, EdgeMalwareFamily)
	}
	if ExtractMalwareFamily("", "x") != nil || ExtractMalwareFamily("x", "") != nil {
		t.Errorf("expected nil for empty inputs")
	}
}

func TestExtractSeenWith(t *testing.T) {
	t.Parallel()
	edges := ExtractSeenWith("ioc1", "ioc2")
	if len(edges) != 2 {
		t.Fatalf("expected 2 bidirectional edges, got %d", len(edges))
	}
	if edges[0].Kind != EdgeSeenWith || edges[1].Kind != EdgeSeenWith {
		t.Errorf("expected seen_with edges")
	}
	if ExtractSeenWith("", "x") != nil || ExtractSeenWith("x", "x") != nil {
		t.Errorf("expected nil for empty or identical inputs")
	}
}

func TestGraphAddAndGet(t *testing.T) {
	t.Parallel()
	g := NewGraph()
	e := &Entity{ID: EntityID(KindDomain, "example.com"), Kind: KindDomain, Value: "example.com"}
	g.AddEntity(e)
	if got := g.GetEntity(e.ID); got != e {
		t.Fatalf("GetEntity returned %v, want %v", got, e)
	}
	if got := g.GetEntity("missing"); got != nil {
		t.Fatalf("GetEntity for missing id returned %v, want nil", got)
	}
	g.AddEntity(nil) // should be a no-op
	g.AddEdge(nil)   // should be a no-op
	if len(g.Edges()) != 0 {
		t.Fatalf("expected 0 edges after nil AddEdge")
	}
}

func TestGraphNeighbors(t *testing.T) {
	t.Parallel()
	g := NewGraph()
	domain := &Entity{ID: EntityID(KindDomain, "example.com"), Kind: KindDomain, Value: "example.com"}
	ip1 := &Entity{ID: EntityID(KindIP, "1.2.3.4"), Kind: KindIP, Value: "1.2.3.4"}
	ip2 := &Entity{ID: EntityID(KindIP, "5.6.7.8"), Kind: KindIP, Value: "5.6.7.8"}
	for _, e := range []*Entity{domain, ip1, ip2} {
		g.AddEntity(e)
	}
	for _, e := range ExtractResolvesTo("example.com", []string{"1.2.3.4", "5.6.7.8"}) {
		g.AddEdge(&e)
	}
	neighbors := g.Neighbors(domain.ID)
	if len(neighbors) != 2 {
		t.Fatalf("expected 2 neighbors, got %d", len(neighbors))
	}
	got := map[string]bool{}
	for _, n := range neighbors {
		got[n.ID] = true
	}
	if !got[ip1.ID] || !got[ip2.ID] {
		t.Fatalf("neighbors missing expected IPs: %v", got)
	}
}

func TestGraphTraverse(t *testing.T) {
	t.Parallel()
	g := NewGraph()
	// domain -> ip -> asn
	g.AddEntity(&Entity{ID: EntityID(KindDomain, "a.com"), Kind: KindDomain, Value: "a.com"})
	g.AddEntity(&Entity{ID: EntityID(KindIP, "1.2.3.4"), Kind: KindIP, Value: "1.2.3.4"})
	g.AddEntity(&Entity{ID: EntityID(KindASN, "AS123"), Kind: KindASN, Value: "AS123"})
	for _, e := range ExtractResolvesTo("a.com", []string{"1.2.3.4"}) {
		g.AddEdge(&e)
	}
	for _, e := range ExtractMemberOfASN("1.2.3.4", "AS123") {
		g.AddEdge(&e)
	}

	sg0 := g.Traverse(EntityID(KindDomain, "a.com"), 0)
	if len(sg0.Entities) != 1 {
		t.Fatalf("0-hop traverse should return 1 entity, got %d", len(sg0.Entities))
	}

	sg1 := g.Traverse(EntityID(KindDomain, "a.com"), 1)
	if len(sg1.Entities) != 2 {
		t.Fatalf("1-hop traverse should return 2 entities, got %d", len(sg1.Entities))
	}

	sg2 := g.Traverse(EntityID(KindDomain, "a.com"), 2)
	if len(sg2.Entities) != 3 {
		t.Fatalf("2-hop traverse should return 3 entities, got %d", len(sg2.Entities))
	}

	empty := g.Traverse("missing", 3)
	if len(empty.Entities) != 0 {
		t.Fatalf("traverse from missing id should be empty, got %d entities", len(empty.Entities))
	}
}

func TestGraphFindPaths(t *testing.T) {
	t.Parallel()
	g := NewGraph()
	g.AddEntity(&Entity{ID: EntityID(KindDomain, "a.com"), Kind: KindDomain, Value: "a.com"})
	g.AddEntity(&Entity{ID: EntityID(KindIP, "1.2.3.4"), Kind: KindIP, Value: "1.2.3.4"})
	g.AddEntity(&Entity{ID: EntityID(KindASN, "AS123"), Kind: KindASN, Value: "AS123"})
	for _, e := range ExtractResolvesTo("a.com", []string{"1.2.3.4"}) {
		g.AddEdge(&e)
	}
	for _, e := range ExtractMemberOfASN("1.2.3.4", "AS123") {
		g.AddEdge(&e)
	}

	paths := g.FindPaths(EntityID(KindDomain, "a.com"), EntityID(KindASN, "AS123"), 3)
	if len(paths) != 1 {
		t.Fatalf("expected 1 path, got %d", len(paths))
	}
	if len(paths[0]) != 2 {
		t.Fatalf("expected path of length 2, got %d", len(paths[0]))
	}

	// No path within 1 hop.
	short := g.FindPaths(EntityID(KindDomain, "a.com"), EntityID(KindASN, "AS123"), 1)
	if len(short) != 0 {
		t.Fatalf("expected no path within 1 hop, got %d", len(short))
	}

	// Missing endpoints.
	if got := g.FindPaths("missing", EntityID(KindASN, "AS123"), 3); len(got) != 0 {
		t.Fatalf("expected no paths from missing start")
	}
}

func TestSharedInfraClustering(t *testing.T) {
	t.Parallel()
	g := NewGraph()
	// Two domains resolve to the same IP -> one shared-infra cluster.
	for _, id := range []string{"a.com", "b.com"} {
		g.AddEntity(&Entity{ID: EntityID(KindDomain, id), Kind: KindDomain, Value: id})
	}
	g.AddEntity(&Entity{ID: EntityID(KindIP, "1.2.3.4"), Kind: KindIP, Value: "1.2.3.4"})
	for _, e := range ExtractResolvesTo("a.com", []string{"1.2.3.4"}) {
		g.AddEdge(&e)
	}
	for _, e := range ExtractResolvesTo("b.com", []string{"1.2.3.4"}) {
		g.AddEdge(&e)
	}

	clusters := SharedInfraClustering(g)
	if len(clusters) != 1 {
		t.Fatalf("expected 1 cluster, got %d", len(clusters))
	}
	if len(clusters[0].Entities) != 2 {
		t.Fatalf("expected 2 entities in cluster, got %d", len(clusters[0].Entities))
	}
	if clusters[0].Reason != "shared_infrastructure" {
		t.Errorf("reason = %q", clusters[0].Reason)
	}
	if clusters[0].Confidence <= 0 {
		t.Errorf("confidence should be positive, got %f", clusters[0].Confidence)
	}

	// A lone domain with a unique IP should not form a cluster.
	g2 := NewGraph()
	g2.AddEntity(&Entity{ID: EntityID(KindDomain, "c.com"), Kind: KindDomain, Value: "c.com"})
	g2.AddEntity(&Entity{ID: EntityID(KindIP, "9.9.9.9"), Kind: KindIP, Value: "9.9.9.9"})
	for _, e := range ExtractResolvesTo("c.com", []string{"9.9.9.9"}) {
		g2.AddEdge(&e)
	}
	if got := SharedInfraClustering(g2); len(got) != 0 {
		t.Fatalf("expected 0 clusters for lone domain, got %d", len(got))
	}
}

func TestASNClustering(t *testing.T) {
	t.Parallel()
	g := NewGraph()
	for _, ip := range []string{"1.1.1.1", "2.2.2.2"} {
		g.AddEntity(&Entity{ID: EntityID(KindIP, ip), Kind: KindIP, Value: ip})
		for _, e := range ExtractMemberOfASN(ip, "AS999") {
			g.AddEdge(&e)
		}
	}
	clusters := ASNClustering(g)
	if len(clusters) != 1 {
		t.Fatalf("expected 1 ASN cluster, got %d", len(clusters))
	}
	if len(clusters[0].Entities) != 2 {
		t.Fatalf("expected 2 IPs in cluster, got %d", len(clusters[0].Entities))
	}
	if clusters[0].Reason != "asn_clustering" {
		t.Errorf("reason = %q", clusters[0].Reason)
	}

	// Single IP in an ASN should not cluster.
	g2 := NewGraph()
	g2.AddEntity(&Entity{ID: EntityID(KindIP, "3.3.3.3"), Kind: KindIP, Value: "3.3.3.3"})
	for _, e := range ExtractMemberOfASN("3.3.3.3", "AS1") {
		g2.AddEdge(&e)
	}
	if got := ASNClustering(g2); len(got) != 0 {
		t.Fatalf("expected 0 clusters for single IP, got %d", len(got))
	}
}

func TestCertPivot(t *testing.T) {
	t.Parallel()
	g := NewGraph()
	for _, d := range []string{"a.com", "b.com"} {
		g.AddEntity(&Entity{ID: EntityID(KindDomain, d), Kind: KindDomain, Value: d})
		for _, e := range ExtractCertSeen(d, "cert:abc") {
			g.AddEdge(&e)
		}
	}
	clusters := CertPivot(g)
	if len(clusters) != 1 {
		t.Fatalf("expected 1 cert-pivot cluster, got %d", len(clusters))
	}
	if len(clusters[0].Entities) != 2 {
		t.Fatalf("expected 2 domains in cluster, got %d", len(clusters[0].Entities))
	}
	if clusters[0].Reason != "cert_pivot" {
		t.Errorf("reason = %q", clusters[0].Reason)
	}
}

func TestComputeEdgeConfidence(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name          string
		source        string
		sourceConf    float64
		corroborating int
		wantInRange   [2]float64
		mustNotExceed float64
	}{
		{"known source no corroboration", "passive_dns", 0, 0, [2]float64{0.89, 0.91}, 1.0},
		{"unknown source default", "unknown_src", 0, 0, [2]float64{0.69, 0.71}, 1.0},
		{"corroboration boosts", "passive_dns", 0.9, 3, [2]float64{0.9, 1.0}, 1.0},
		{"capped at 1.0", "threat_report", 0.9, 100, [2]float64{1.0, 1.0}, 1.0},
		{"explicit zero falls back to source", "whois", 0, 0, [2]float64{0.84, 0.86}, 1.0},
		{"negative corroboration treated as zero", "passive_dns", 0.9, -5, [2]float64{0.89, 0.91}, 1.0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := ComputeEdgeConfidence(tc.source, tc.sourceConf, tc.corroborating)
			if got < tc.wantInRange[0] || got > tc.wantInRange[1] {
				t.Fatalf("confidence = %f, want in [%f, %f]", got, tc.wantInRange[0], tc.wantInRange[1])
			}
			if got > tc.mustNotExceed {
				t.Fatalf("confidence = %f exceeds cap %f", got, tc.mustNotExceed)
			}
		})
	}
}

func TestSourceBaseConfidence(t *testing.T) {
	t.Parallel()
	if got := SourceBaseConfidence("passive_dns"); got != 0.9 {
		t.Errorf("passive_dns base = %f, want 0.9", got)
	}
	if got := SourceBaseConfidence(""); got != DefaultSourceConfidence {
		t.Errorf("empty source base = %f, want %f", got, DefaultSourceConfidence)
	}
	if got := SourceBaseConfidence("nope"); got != DefaultSourceConfidence {
		t.Errorf("unknown source base = %f, want %f", got, DefaultSourceConfidence)
	}
}
