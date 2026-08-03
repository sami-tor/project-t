package correlation

import "sort"

// Cluster is a group of entities inferred to be related by bounded (1–2 hop)
// graph inference. The ID is a stable hash of the canonical (sorted) member
// set per §10.5, Confidence is the aggregate edge confidence supporting the
// cluster, and Reason is a human-readable explanation of the inference rule.
type Cluster struct {
	ID         string
	Entities   []Entity
	Confidence float64
	Reason     string
}

// infraEdgeKinds are the edge kinds that establish shared-infrastructure
// relationships for clustering: DNS resolution, certificate sightings, and
// WHOIS/registrar linkage.
var infraEdgeKinds = map[string]struct{}{
	EdgeResolvesTo:   {},
	EdgeCertSeen:     {},
	EdgeRegisteredBy: {},
	EdgeHostedOn:     {},
}

// aggregateConfidence returns the mean confidence of the given edges, or 0 when
// the slice is empty.
func aggregateConfidence(edges []*Edge) float64 {
	if len(edges) == 0 {
		return 0
	}
	var sum float64
	for _, e := range edges {
		sum += e.Confidence
	}
	return sum / float64(len(edges))
}

// clusterFromGroups builds Cluster values from a mapping of pivot entity ID to
// the set of source entity IDs pointing into it via the relevant edges. Only
// groups with at least two members produce a cluster. Each cluster's members
// are sorted by ID for a canonical, stable ordering.
func clusterFromGroups(groups map[string][]string, reason string, confidenceOf func(pivotID string) float64) []*Cluster {
	var clusters []*Cluster
	for pivotID, members := range groups {
		// Deduplicate members.
		seen := make(map[string]struct{}, len(members))
		unique := make([]string, 0, len(members))
		for _, m := range members {
			if _, ok := seen[m]; ok {
				continue
			}
			seen[m] = struct{}{}
			unique = append(unique, m)
		}
		if len(unique) < 2 {
			continue
		}
		sort.Strings(unique)

		entities := make([]Entity, 0, len(unique))
		for _, id := range unique {
			entities = append(entities, Entity{ID: id, Kind: kindOf(id), Value: valueOf(id)})
		}
		clusters = append(clusters, &Cluster{
			ID:         StableID(unique),
			Entities:   entities,
			Confidence: confidenceOf(pivotID),
			Reason:     reason,
		})
	}
	// Stable ordering of output clusters by ID for deterministic test results.
	sort.Slice(clusters, func(i, j int) bool { return clusters[i].ID < clusters[j].ID })
	return clusters
}

// kindOf extracts the kind prefix from a "kind:value" entity ID. It returns
// KindIOC when the ID has no recognizable prefix.
func kindOf(id string) string {
	for i := 0; i < len(id); i++ {
		if id[i] == ':' {
			return id[:i]
		}
	}
	return KindIOC
}

// valueOf extracts the value portion from a "kind:value" entity ID. It returns
// the whole ID when no separator is present.
func valueOf(id string) string {
	for i := 0; i < len(id); i++ {
		if id[i] == ':' {
			return id[i+1:]
		}
	}
	return id
}

// groupByPivot groups graph edges by their ToID, but only for edges whose Kind
// is accepted by the keep predicate. It returns, for each pivot (ToID) entity,
// the set of source (FromID) entities pointing into it and the supporting edges
// used for confidence aggregation.
func groupByPivot(graph *Graph, keep func(kind string) bool) map[string]*pivotGroup {
	groups := make(map[string]*pivotGroup)
	for _, e := range graph.edges {
		if !keep(e.Kind) {
			continue
		}
		g, ok := groups[e.ToID]
		if !ok {
			g = &pivotGroup{members: make(map[string]struct{})}
			groups[e.ToID] = g
		}
		g.members[e.FromID] = struct{}{}
		g.edges = append(g.edges, e)
	}
	return groups
}

// pivotGroup is the intermediate aggregation result for a single pivot entity:
// the set of source entities pointing into it and the edges supporting them.
type pivotGroup struct {
	members map[string]struct{}
	edges   []*Edge
}

// clustersFromPivotGroups converts pivot groups into Cluster values with the
// given reason. Only groups with at least two members produce a cluster.
func clustersFromPivotGroups(groups map[string]*pivotGroup, reason string) []*Cluster {
	memberSets := make(map[string][]string, len(groups))
	confidenceOf := make(map[string]float64, len(groups))
	for pivotID, g := range groups {
		memberSets[pivotID] = sortedKeys(g.members)
		confidenceOf[pivotID] = aggregateConfidence(g.edges)
	}
	return clusterFromGroups(memberSets, reason, func(pivotID string) float64 {
		return confidenceOf[pivotID]
	})
}

// SharedInfraClustering finds entities (typically domains) that share common
// infrastructure — an IP, certificate, or registrar — via resolves_to,
// cert_seen, registered_by, or hosted_on edges. Each shared infrastructure
// node yields one cluster containing all the entities that point into it.
// Implements the shared-infrastructure clustering rule from §10.3/§10.5.
func SharedInfraClustering(graph *Graph) []*Cluster {
	if graph == nil {
		return nil
	}
	groups := groupByPivot(graph, func(kind string) bool {
		_, ok := infraEdgeKinds[kind]
		return ok
	})
	return clustersFromPivotGroups(groups, "shared_infrastructure")
}

// ASNClustering groups IPs that belong to the same ASN via member_of_asn edges.
// Each ASN with at least two member IPs yields a cluster. Implements the ASN
// clustering rule from §10.3/§10.5.
func ASNClustering(graph *Graph) []*Cluster {
	if graph == nil {
		return nil
	}
	groups := groupByPivot(graph, func(kind string) bool { return kind == EdgeMemberOfASN })
	return clustersFromPivotGroups(groups, "asn_clustering")
}

// CertPivot pivots on shared certificates: domains that present the same
// certificate (cert_seen edges) are linked into a cluster. This is the cert
// pivot rule from §10.3. It is a specialized view of SharedInfraClustering
// restricted to cert_seen edges, provided separately for analyst pivoting.
func CertPivot(graph *Graph) []*Cluster {
	if graph == nil {
		return nil
	}
	groups := groupByPivot(graph, func(kind string) bool { return kind == EdgeCertSeen })
	return clustersFromPivotGroups(groups, "cert_pivot")
}
