package solver

import (
	"context"
	"errors"
	"io"
	"maps"
	"slices"
	"time"

	"github.com/moby/buildkit/util/bklog"

	"github.com/moby/buildkit/client"
	"github.com/moby/buildkit/util/progress"
	digest "github.com/opencontainers/go-digest"
)

func (j *Job) Status(ctx context.Context, ch chan *client.SolveStatus) error {
	vs := newVertexStream()
	pr := j.pr.Reader(ctx)
	defer func() {
		if enc := vs.encore(); len(enc) > 0 {
			ch <- &client.SolveStatus{Vertexes: enc}
		}
		close(ch)
	}()

	for {
		p, err := pr.Read(ctx)
		if err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return err
		}
		ss := &client.SolveStatus{}
		for _, p := range p {
			switch v := p.Sys.(type) {
			case client.Vertex:
				delete(vs.cacheKeyFailed, v.Digest)
				ss.Vertexes = append(ss.Vertexes, vs.append(v)...)
			case cacheKeyFailure:
				vs.cacheKeyFailed[v.vertex.Digest] = struct{}{}
				ss.Vertexes = append(ss.Vertexes, vs.append(v.vertex)...)
			case mergedVertex:
				vs.addMerge(v)

			case progress.Status:
				vtx, ok := p.Meta("vertex")
				if !ok {
					bklog.G(ctx).Warnf("progress %s status without vertex info", p.ID)
					continue
				}
				vs := &client.VertexStatus{
					ID:        p.ID,
					Vertex:    vtx.(digest.Digest),
					Name:      v.Action,
					Total:     int64(v.Total),
					Current:   int64(v.Current),
					Timestamp: p.Timestamp,
					Started:   v.Started,
					Completed: v.Completed,
				}
				ss.Statuses = append(ss.Statuses, vs)
			case client.VertexLog:
				vtx, ok := p.Meta("vertex")
				if !ok {
					bklog.G(ctx).Warnf("progress %s log without vertex info", p.ID)
					continue
				}
				if v.Vertex == "" {
					v.Vertex = vtx.(digest.Digest)
				}
				v.Timestamp = p.Timestamp
				ss.Logs = append(ss.Logs, &v)
			case client.VertexWarning:
				vtx, ok := p.Meta("vertex")
				if !ok {
					bklog.G(ctx).Warnf("progress %s warning without vertex info", p.ID)
					continue
				}
				if v.Vertex == "" {
					v.Vertex = vtx.(digest.Digest)
				}
				ss.Warnings = append(ss.Warnings, &v)
			}
		}
		slices.SortFunc(ss.Vertexes, func(a, b *client.Vertex) int {
			if a.Started == nil {
				return -1
			}
			if b.Started == nil {
				return 1
			}
			return a.Started.Compare(*b.Started)
		})
		slices.SortFunc(ss.Statuses, func(a, b *client.VertexStatus) int {
			return a.Timestamp.Compare(b.Timestamp)
		})
		slices.SortFunc(ss.Logs, func(a, b *client.VertexLog) int {
			return a.Timestamp.Compare(b.Timestamp)
		})

		select {
		case <-ctx.Done():
			return context.Cause(ctx)
		case ch <- ss:
		}
	}
}

// cacheKeyFailure is a vertex update for a cache key failure.
type cacheKeyFailure struct {
	vertex client.Vertex
}

// mergedVertex records that the edge of digest was merged into the edge of
// target. It is not sent to clients.
type mergedVertex struct {
	digest digest.Digest
	target digest.Digest
}

type vertexStream struct {
	cache          map[digest.Digest]*client.Vertex
	wasCached      map[digest.Digest]struct{}
	cacheKeyFailed map[digest.Digest]struct{}
	mergedInto     map[digest.Digest]map[digest.Digest]struct{} // targets of the merged outputs of a vertex
}

func newVertexStream() *vertexStream {
	return &vertexStream{
		cache:          map[digest.Digest]*client.Vertex{},
		wasCached:      map[digest.Digest]struct{}{},
		cacheKeyFailed: map[digest.Digest]struct{}{},
		mergedInto:     map[digest.Digest]map[digest.Digest]struct{}{},
	}
}

func (vs *vertexStream) append(v client.Vertex) []*client.Vertex {
	var out []*client.Vertex
	vs.cache[v.Digest] = &v
	// inputs of a vertex with a cache key failure may not have been resolved
	_, failed := vs.cacheKeyFailed[v.Digest]
	if v.Started != nil && !failed {
		for _, inp := range v.Inputs {
			if inpv, ok := vs.cache[inp]; ok {
				if !inpv.Cached && inpv.Completed == nil {
					inpv.Cached = true
					inpv.Started = v.Started
					inpv.Completed = v.Started
					out = append(out, vs.append(*inpv)...)
					delete(vs.cache, inp)
				}
			}
		}
	}
	if v.Cached {
		vs.markCached(v.Digest)
	}

	vcopy := v
	return append(out, &vcopy)
}

func (vs *vertexStream) markCached(dgst digest.Digest) {
	if v, ok := vs.cache[dgst]; ok {
		if _, ok := vs.wasCached[dgst]; !ok {
			for _, inp := range v.Inputs {
				vs.markCached(inp)
			}
		}
		vs.wasCached[dgst] = struct{}{}
	}
}

func (vs *vertexStream) encore() []*client.Vertex {
	var out []*client.Vertex
	now := time.Now()
	nr := notRun{used: map[digest.Digest]bool{}}
	for _, v := range vs.cache {
		if v.Started != nil && v.Completed == nil {
			v.Completed = &now
			if _, ok := vs.wasCached[v.Digest]; !ok && v.Error == "" {
				v.Error = context.Canceled.Error()
			}
			out = append(out, v)
		} else if _, ok := vs.cacheKeyFailed[v.Digest]; ok {
			vs.walkNotRun(&nr, v.Inputs, false)
		}
	}
	// complete after walking all paths so the result does not depend on order
	for _, dgst := range nr.order {
		v := vs.cache[dgst]
		v.Started = &now
		v.Completed = &now
		// clients that don't know about Skipped show skipped vertices as cached
		v.Cached = true
		v.Skipped = !nr.used[dgst]
		out = append(out, v)
	}
	return out
}

// notRun collects the never started inputs of vertices with a cache key
// failure.
type notRun struct {
	used  map[digest.Digest]bool // result was used through a completed merge
	order []digest.Digest        // inputs first
}

func (vs *vertexStream) walkNotRun(nr *notRun, inputs []digest.Digest, used bool) {
	for _, dgst := range inputs {
		v, ok := vs.cache[dgst]
		if !ok || v.Started != nil {
			continue
		}
		if _, ok := vs.wasCached[dgst]; ok {
			continue
		}
		used := used || vs.completedByMerge(dgst)
		prev, seen := nr.used[dgst]
		// walk a vertex again only if this path shows its result was used
		if seen && (prev || !used) {
			continue
		}
		nr.used[dgst] = used
		vs.walkNotRun(nr, v.Inputs, used)
		if !seen {
			nr.order = append(nr.order, dgst)
		}
	}
}

func (vs *vertexStream) addMerge(m mergedVertex) {
	if vs.mergedInto[m.digest] == nil {
		vs.mergedInto[m.digest] = map[digest.Digest]struct{}{}
	}
	vs.mergedInto[m.digest][m.target] = struct{}{}
}

// completedByMerge reports whether an output of the vertex was merged into a
// vertex that completed.
func (vs *vertexStream) completedByMerge(dgst digest.Digest) bool {
	seen := map[digest.Digest]struct{}{}
	targets := slices.Collect(maps.Keys(vs.mergedInto[dgst]))
	for len(targets) > 0 {
		target := targets[len(targets)-1]
		targets = targets[:len(targets)-1]
		if _, ok := seen[target]; ok {
			continue
		}
		seen[target] = struct{}{}
		if _, ok := vs.wasCached[target]; ok {
			// a cache load that failed or was canceled didn't produce a result
			if v, ok := vs.cache[target]; !ok || v.Error == "" {
				return true
			}
		}
		if v, ok := vs.cache[target]; ok && v.Completed != nil && v.Error == "" {
			return true
		}
		targets = slices.AppendSeq(targets, maps.Keys(vs.mergedInto[target]))
	}
	return false
}
