package snapshot

import (
	"context"
	"sync"

	"github.com/containerd/containerd/v2/core/leases"
	"github.com/containerd/log"
	"github.com/moby/moby/v2/daemon/internal/layer"
	bolt "go.etcd.io/bbolt"
)

type sLM struct {
	manager leases.Manager
	s       *snapshotter

	mu         sync.Mutex
	byLease    map[string]map[string]struct{}
	bySnapshot map[string]map[string]struct{}
}

func newLeaseManager(s *snapshotter, lm leases.Manager) *sLM {
	return &sLM{
		s:       s,
		manager: lm,

		byLease:    map[string]map[string]struct{}{},
		bySnapshot: map[string]map[string]struct{}{},
	}
}

func (l *sLM) Create(ctx context.Context, opts ...leases.Opt) (leases.Lease, error) {
	return l.manager.Create(ctx, opts...)
}

func (l *sLM) Delete(ctx context.Context, lease leases.Lease, opts ...leases.DeleteOpt) error {
	if err := l.manager.Delete(ctx, lease, opts...); err != nil {
		return err
	}
	l.mu.Lock()
	if snaps, ok := l.byLease[lease.ID]; ok {
		for sID := range snaps {
			l.delRef(lease.ID, sID)
		}
	}
	l.mu.Unlock()
	return nil
}

func (l *sLM) List(ctx context.Context, filters ...string) ([]leases.Lease, error) {
	return l.manager.List(ctx, filters...)
}

func (l *sLM) AddResource(ctx context.Context, lease leases.Lease, resource leases.Resource) error {
	if resource.Type != "snapshots/default" {
		return l.manager.AddResource(ctx, lease, resource)
	}

	// Hold the lock across the durable addition, the in-memory bookkeeping
	// and any rollback, so that the durable mutation and the mirrored state
	// are serialized together.
	l.mu.Lock()
	defer l.mu.Unlock()

	if err := l.manager.AddResource(ctx, lease, resource); err != nil {
		return err
	}
	if err := l.addRef(lease.ID, resource.ID); err != nil {
		// Undo the durable addition so that a retry does not see the
		// resource as already recorded.
		if derr := l.manager.DeleteResource(ctx, lease, resource); derr != nil {
			log.G(ctx).WithError(derr).Warnf("failed to roll back resource %s on lease %s", resource.ID, lease.ID)
		}
		return err
	}
	return nil
}

func (l *sLM) DeleteResource(ctx context.Context, lease leases.Lease, resource leases.Resource) error {
	if resource.Type != "snapshots/default" {
		return l.manager.DeleteResource(ctx, lease, resource)
	}

	// Hold the lock across the durable delete and the in-memory bookkeeping,
	// so that they are serialized the same way as AddResource.
	l.mu.Lock()
	defer l.mu.Unlock()

	if err := l.manager.DeleteResource(ctx, lease, resource); err != nil {
		return err
	}
	l.delRef(lease.ID, resource.ID)
	return nil
}

func (l *sLM) ListResources(ctx context.Context, lease leases.Lease) ([]leases.Resource, error) {
	return l.manager.ListResources(ctx, lease)
}

func (l *sLM) addRef(lID, sID string) error {
	if snapshots, ok := l.byLease[lID]; ok {
		if _, ok := snapshots[sID]; ok {
			return nil
		}
	}

	leases, ok := l.bySnapshot[sID]
	load := !ok

	// Retain the layer and persist the metadata before recording the lease,
	// so that a failure is not reported as a successful lease.
	var lay layer.Layer
	if load {
		var err error
		lay, err = l.s.getLayer(sID, true)
		if err != nil {
			return err
		}
	}
	if _, ok := l.s.chainID(sID); ok {
		if err := l.s.db.Update(func(tx *bolt.Tx) error {
			b, err := tx.CreateBucketIfNotExists([]byte(lID))
			if err != nil {
				return err
			}
			return b.Put(keyChainID, []byte(sID))
		}); err != nil {
			if load {
				// Undo the reference acquired by getLayer so that a failed
				// lease does not keep the layer alive.
				l.s.mu.Lock()
				delete(l.s.refs, sID)
				l.s.mu.Unlock()
				layer.ReleaseAndLog(l.s.opt.LayerStore, lay)
			}
			return err
		}
	}

	if load {
		leases = map[string]struct{}{}
		l.bySnapshot[sID] = leases
	}
	snapshots, ok := l.byLease[lID]
	if !ok {
		snapshots = map[string]struct{}{}
		l.byLease[lID] = snapshots
	}
	snapshots[sID] = struct{}{}
	leases[lID] = struct{}{}

	return nil
}

func (l *sLM) delRef(lID, sID string) {
	snapshots, ok := l.byLease[lID]
	if ok {
		delete(snapshots, sID)
		if len(snapshots) == 0 {
			delete(l.byLease, lID)
		}
	}
	leases, ok := l.bySnapshot[sID]
	if ok {
		delete(leases, lID)
		if len(leases) == 0 {
			delete(l.bySnapshot, sID)
			if err := l.s.remove(context.TODO(), sID); err != nil {
				log.G(context.TODO()).Warnf("failed to remove snapshot %v", sID)
			}
		}
	}
}
