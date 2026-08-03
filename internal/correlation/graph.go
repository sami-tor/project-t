package correlation

import (
	"sort"
	"time"
)

// Subgraph is a bounded slice of the full graph returned by traversal
// operations. It captures the entities and edges reachable within the
// requested hop budget.
type Subgraph struct {
	Entities []*Entity
	Edges    []*Edge
}

// NewGraph returns an empty in-memory correlation graph ready to receive
// entities and edges.
func NewGraph() *Graph {
	return &Graph{
		entities: make(map[string]*Entity),
	}
}

// AddEntity inserts e into the graph, keyed by e.ID. If an entity with the same
// ID already exists it is replaced. AddEntity is a no-op when e is nil.
func (g *Graph) AddEntity(e *Entity) {
	if e == nil {
		return
	}
	g.entities[e.ID] = e
}

// AddEdge appends e to the graph's edge list. AddEdge is a no-op when e is nil.
// AddEdge does not insert the referenced entities; callers are responsible for
// adding them via AddEntity.
func (g *Graph) AddEdge(e *Edge) {
	if e == nil {
		return
	}
	g.edges = append(g.edges, e)
}

// GetEntity returns the entity with the given ID, or nil if no such entity
// exists in the graph.
func (g *Graph) GetEntity(id string) *Entity {
	return g.entities[id]
}

// Entities returns all entities in the graph. The order is not guaranteed to
// match insertion order.
func (g *Graph) Entities() []*Entity {
	out := make([]*Entity, 0, len(g.entities))
	for _, e := range g.entities {
		out = append(out, e)
	}
	return out
}

// Edges returns all edges in the graph in insertion order.
func (g *Graph) Edges() []*Edge {
	return g.edges
}

// adjacentEdges returns all edges touching id in either direction.
func (g *Graph) adjacentEdges(id string) []*Edge {
	var out []*Edge
	for _, e := range g.edges {
		if e.FromID == id || e.ToID == id {
			out = append(out, e)
		}
	}
	return out
}

// neighborID returns the endpoint of e that is not id. If both endpoints equal
// id (a self-loop), id is returned.
func neighborID(e *Edge, id string) string {
	if e.FromID == id {
		return e.ToID
	}
	return e.FromID
}

// Neighbors returns the 1-hop neighbors of the entity with the given ID,
// following edges in either direction. Each neighbor appears once even if
// connected by multiple edges. Returns nil if the entity has no neighbors.
func (g *Graph) Neighbors(entityID string) []*Entity {
	seen := make(map[string]struct{})
	var out []*Entity
	for _, e := range g.adjacentEdges(entityID) {
		nid := neighborID(e, entityID)
		if nid == entityID {
			continue
		}
		if _, ok := seen[nid]; ok {
			continue
		}
		seen[nid] = struct{}{}
		if n := g.entities[nid]; n != nil {
			out = append(out, n)
		}
	}
	return out
}

// Traverse performs a breadth-first traversal from startID, following edges in
// either direction, up to hops hops. The returned Subgraph contains every
// reachable entity (including the start) and every traversed edge. If hops is
// less than 1 the result contains only the start entity (when present). A
// non-existent startID yields an empty Subgraph.
func (g *Graph) Traverse(startID string, hops int) *Subgraph {
	sg := &Subgraph{}
	if _, ok := g.entities[startID]; !ok {
		return sg
	}
	if hops < 0 {
		hops = 0
	}

	visited := map[string]struct{}{startID: {}}
	sg.Entities = append(sg.Entities, g.entities[startID])

	frontier := []string{startID}
	for h := 0; h < hops; h++ {
		var next []string
		for _, cur := range frontier {
			for _, e := range g.adjacentEdges(cur) {
				nid := neighborID(e, cur)
				sg.Edges = append(sg.Edges, e)
				if _, ok := visited[nid]; ok {
					continue
				}
				visited[nid] = struct{}{}
				if ent := g.entities[nid]; ent != nil {
					sg.Entities = append(sg.Entities, ent)
				}
				next = append(next, nid)
			}
		}
		frontier = next
		if len(frontier) == 0 {
			break
		}
	}
	return sg
}

// FindPaths returns all simple (acyclic) paths from fromID to toID whose length
// in hops does not exceed maxHops. Each path is returned as an ordered slice of
// edges. The result is empty when no path exists within the hop budget. A
// maxHops of less than 1 is treated as 1.
func (g *Graph) FindPaths(fromID, toID string, maxHops int) [][]*Edge {
	if maxHops < 1 {
		maxHops = 1
	}
	if _, ok := g.entities[fromID]; !ok {
		return nil
	}
	if _, ok := g.entities[toID]; !ok {
		return nil
	}

	var results [][]*Edge
	var current []*Edge
	visited := map[string]struct{}{fromID: {}}

	var dfs func(nodeID string, depth int)
	dfs = func(nodeID string, depth int) {
		if nodeID == toID {
			if len(current) > 0 {
				path := make([]*Edge, len(current))
				copy(path, current)
				results = append(results, path)
			}
			return
		}
		if depth >= maxHops {
			return
		}
		for _, e := range g.adjacentEdges(nodeID) {
			nid := neighborID(e, nodeID)
			if _, ok := visited[nid]; ok {
				continue
			}
			visited[nid] = struct{}{}
			current = append(current, e)
			dfs(nid, depth+1)
			current = current[:len(current)-1]
			delete(visited, nid)
		}
	}

	dfs(fromID, 0)
	return results
}

// nowUTC returns the current time in UTC. It is a variable so tests can stub it.
var nowUTC = func() time.Time { return time.Now().UTC() }

// sortedKeys returns the keys of m in sorted order.
func sortedKeys(m map[string]struct{}) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
