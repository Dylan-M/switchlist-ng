//
// graph.go - Railway network topology and pathfinding algorithms
//
// Based on original SwitchList-NG algorithm by Robert Bowdidge
// Copyright (c) 2025 Dylan Myers <ralgith@gmail.com>
// All rights reserved.
//
// Redistribution and use in source and binary forms, with or without
// modification, are permitted provided that the following conditions
// are met:
// 1. Redistributions of source code must retain the above copyright
//    notice, this list of conditions and the following disclaimer.
// 2. Redistributions in binary form must reproduce the above copyright
//    notice, this list of conditions and the following disclaimer in the
//    documentation and/or other materials provided with the distribution.
//
// THIS SOFTWARE IS PROVIDED BY THE AUTHOR AND CONTRIBUTORS ``AS IS'' AND
// ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT LIMITED TO, THE
// IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR A PARTICULAR PURPOSE
// ARE DISCLAIMED.  IN NO EVENT SHALL THE AUTHOR OR CONTRIBUTORS BE LIABLE
// FOR ANY DIRECT, INDIRECT, INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL
// DAMAGES (INCLUDING, BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS
// OR SERVICES; LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION)
// HOWEVER CAUSED AND ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT
// LIABILITY, OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY
// OUT OF THE USE OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF
// SUCH DAMAGE.
//

package algorithms

import (
	"fmt"
	"sort"

	"github.com/dylanmyers/switchlist-ng/internal/models"
)

// LayoutGraph represents the railway network topology
// built from train routes. It infers station connectivity.
type LayoutGraph struct {
	// Map of station ID to LayoutNode
	stationNodes map[string]*LayoutNode
	// Starting stations in the layout
	starts map[string]*LayoutNode
}

// LayoutNode represents a station in the graph
type LayoutNode struct {
	StationID string
	Station   *models.Place
	// Bidirectional edges to/from this node
	edges map[string]*LayoutEdge
	// For graph traversal
	visited bool
}

// LayoutEdge represents a direct connection between adjacent stations
type LayoutEdge struct {
	From        *LayoutNode
	To          *LayoutNode
	Occurrences int // How many trains use this connection
}

// NewLayoutGraph creates a new layout graph from trains and places
func NewLayoutGraph(trains []*models.Train, places []*models.Place) *LayoutGraph {
	g := &LayoutGraph{
		stationNodes: make(map[string]*LayoutNode),
		starts:       make(map[string]*LayoutNode),
	}

	// Create nodes for all stations
	for _, place := range places {
		g.stationNodes[place.ID] = &LayoutNode{
			StationID: place.ID,
			Station:   place,
			edges:     make(map[string]*LayoutEdge),
			visited:   false,
		}
	}

	// Build adjacency table from train routes
	adjacencyTable := NewAdjacencyTable()

	// Process each train's stops
	for _, train := range trains {
		if train.Stops == nil || len(train.Stops) == 0 {
			continue
		}

		// Register the first stop as a starting point
		if len(train.Stops) > 0 {
			firstStationID := train.Stops[0]
			if node, exists := g.stationNodes[firstStationID]; exists {
				g.starts[firstStationID] = node
			}
		}

		// Add edges for consecutive stops
		for i := 0; i < len(train.Stops)-1; i++ {
			from := train.Stops[i]
			to := train.Stops[i+1]
			adjacencyTable.AddPair(from, to)
		}
	}

	// Convert adjacency table to edges, only adding direct connections
	for from, toMap := range adjacencyTable.pairs {
		for to, count := range toMap {
			if fromNode, ok := g.stationNodes[from]; ok {
				if toNode, ok := g.stationNodes[to]; ok {
					edge := &LayoutEdge{
						From:        fromNode,
						To:          toNode,
						Occurrences: count,
					}
					fromNode.edges[to] = edge
					// Add reverse edge (bidirectional graph)
					reverseEdge := &LayoutEdge{
						From:        toNode,
						To:          fromNode,
						Occurrences: count,
					}
					toNode.edges[from] = reverseEdge
				}
			}
		}
	}

	return g
}

// EdgeExists returns true if there is a direct edge between stations
func (g *LayoutGraph) EdgeExists(fromID, toID string) bool {
	if fromNode, ok := g.stationNodes[fromID]; ok {
		_, exists := fromNode.edges[toID]
		return exists
	}
	return false
}

// GetNode returns a layout node by station ID
func (g *LayoutGraph) GetNode(stationID string) *LayoutNode {
	return g.stationNodes[stationID]
}

// GetNeighbors returns all adjacent stations to a given station
func (g *LayoutGraph) GetNeighbors(stationID string) []*LayoutNode {
	var neighbors []*LayoutNode
	if node, ok := g.stationNodes[stationID]; ok {
		for _, edge := range node.edges {
			neighbors = append(neighbors, edge.To)
		}
	}
	return neighbors
}

// FindPath finds a route between two stations using BFS
func (g *LayoutGraph) FindPath(fromID, toID string) ([]string, error) {
	if fromID == toID {
		return []string{fromID}, nil
	}

	// BFS to find shortest path
	visited := make(map[string]bool)
	queue := []string{fromID}
	parent := make(map[string]string)

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		if visited[current] {
			continue
		}
		visited[current] = true

		if current == toID {
			// Reconstruct path
			path := []string{toID}
			for parent[toID] != "" {
				toID = parent[toID]
				path = append([]string{toID}, path...)
			}
			return path, nil
		}

		neighbors := g.GetNeighbors(current)
		for _, neighbor := range neighbors {
			if !visited[neighbor.StationID] {
				parent[neighbor.StationID] = current
				queue = append(queue, neighbor.StationID)
			}
		}
	}

	return nil, fmt.Errorf("no path exists from %s to %s", fromID, toID)
}

// AdjacencyTable tracks adjacent station pairs from train routes
type AdjacencyTable struct {
	// Map of from-station to to-station counts
	pairs map[string]map[string]int
}

// NewAdjacencyTable creates a new adjacency table
func NewAdjacencyTable() *AdjacencyTable {
	return &AdjacencyTable{
		pairs: make(map[string]map[string]int),
	}
}

// AddPair records a connection between two stations
func (at *AdjacencyTable) AddPair(from, to string) {
	if _, ok := at.pairs[from]; !ok {
		at.pairs[from] = make(map[string]int)
	}
	at.pairs[from][to]++
}

// StationsInReasonableOrder returns stations in a display-friendly order
func (g *LayoutGraph) StationsInReasonableOrder() []*LayoutNode {
	// Clear visited flags
	for _, node := range g.stationNodes {
		node.visited = false
	}

	var result []*LayoutNode

	// Start from beginning stations and do depth-first traversal.
	// Iterate starts sorted by occurrence-like heuristic to be repeatable.
	// Convert starts map to slice and sort by node edge occurrences sum.
	var startNodes []*LayoutNode
	for _, n := range g.starts {
		startNodes = append(startNodes, n)
	}
	// Simple stable sort by total outgoing occurrence count (descending)
	sort.Slice(startNodes, func(i, j int) bool {
		sumI := 0
		for _, e := range startNodes[i].edges {
			sumI += e.Occurrences
		}
		sumJ := 0
		for _, e := range startNodes[j].edges {
			sumJ += e.Occurrences
		}
		if sumI == sumJ {
			return startNodes[i].StationID < startNodes[j].StationID
		}
		return sumI > sumJ
	})

	for _, startNode := range startNodes {
		if !startNode.visited {
			g.depthFirstOrder(startNode, &result)
		}
	}

	// Add any remaining unvisited stations
	for _, node := range g.stationNodes {
		if !node.visited {
			result = append(result, node)
		}
	}

	return result
}

// depthFirstOrder performs DFS for station ordering
func (g *LayoutGraph) depthFirstOrder(node *LayoutNode, result *[]*LayoutNode) {
	if node.visited {
		return
	}
	node.visited = true
	*result = append(*result, node)

	// Visit neighbors
	// Sort edges by occurrences so common paths are visited first.
	var edges []*LayoutEdge
	for _, e := range node.edges {
		edges = append(edges, e)
	}
	sort.Slice(edges, func(i, j int) bool {
		if edges[i].Occurrences == edges[j].Occurrences {
			return edges[i].To.StationID < edges[j].To.StationID
		}
		return edges[i].Occurrences > edges[j].Occurrences
	})
	for _, edge := range edges {
		if !edge.To.visited {
			g.depthFirstOrder(edge.To, result)
		}
	}
}
