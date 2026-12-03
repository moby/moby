package snapshot

import (
	"context"
	"errors"
	"sync"

	"github.com/containerd/containerd/v2/core/leases"
	"github.com/containerd/log"
	"github.com/moby/buildkit/snapshot"
	"github.com/moby/moby/v2/daemon/internal/layer"
	bolt "go.etcd.io/bbolt"
	berrors "go.etcd.io/bbolt/errors"
)

type sLM struct {
	manager leases.Manager
	s       *snapshotter

	mu         sync.Mutex
	byLease    map[string]map[string]string
	bySnapshot map[string]map[leaseResource]struct{}
}

type leaseResource struct {
	leaseID    string
	snapshotID string
}

func newLeaseManager(s *snapshotter, lm leases.Manager) *sLM {
	return &sLM{
		s:       s,
		manager: lm,

		byLease:    map[string]map[string]string{},
		bySnapshot: map[string]map[leaseResource]struct{}{},
	}
}

func (l *sLM) Create(ctx context.Context, opts ...leases.Opt) (leases.Lease, error) {
	return l.manager.Create(ctx, opts...)
}

func (l *sLM) Delete(ctx context.Context, lease leases.Lease, opts ...leases.DeleteOpt) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if err := l.manager.Delete(ctx, lease, opts...); err != nil {
		return err
	}
	if snaps, ok := l.byLease[lease.ID]; ok {
		for sID := range snaps {
			if err := l.delRef(lease.ID, sID); err != nil {
				return err
			}
		}
	}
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

	resources, err := l.manager.ListResources(ctx, lease)
	if err != nil {
		return err
	}
	alreadyAdded := false
	for _, existing := range resources {
		if existing == resource {
			alreadyAdded = true
			break
		}
	}

	if err := l.manager.AddResource(ctx, lease, resource); err != nil {
		return err
	}
	if err := l.addRef(lease.ID, resource.ID); err != nil {
		if !alreadyAdded {
			// Undo only the durable addition made by this call.
			if derr := l.manager.DeleteResource(ctx, lease, resource); derr != nil {
				log.G(ctx).WithError(derr).Warnf("failed to roll back resource %s on lease %s", resource.ID, lease.ID)
				l.recordRef(lease.ID, resource.ID, "")
			}
		} else {
			l.recordRef(lease.ID, resource.ID, "")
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
	return l.delRef(lease.ID, resource.ID)
}

func (l *sLM) ListResources(ctx context.Context, lease leases.Lease) ([]leases.Resource, error) {
	return l.manager.ListResources(ctx, lease)
}

func (l *sLM) addRef(lID, sID string) error {
	pending := false
	if snapshots, ok := l.byLease[lID]; ok {
		if cacheKey, ok := snapshots[sID]; ok && cacheKey != "" {
			return nil
		} else if ok {
			pending = true
		}
	}

	cacheKey, err := l.s.resolveLayerKey(sID)
	if err != nil {
		return err
	}
	owners := l.bySnapshot[cacheKey]

	// Retain the layer and persist the metadata before recording the lease,
	// so that a failure is not reported as a successful lease.
	var lay layer.Layer
	var acquired bool
	if owners == nil {
		var actualKey string
		lay, actualKey, acquired, err = l.s.getLayerWithRef(sID, true)
		if err != nil {
			if errors.Is(err, layer.ErrLayerDoesNotExist) && l.pendingResource(sID) {
				l.recordRef(lID, sID, "")
				return nil
			}
			return err
		}
		if lay == nil && l.pendingResource(sID) {
			l.recordRef(lID, sID, "")
			return nil
		}
		cacheKey = actualKey
		owners = l.bySnapshot[cacheKey]
	}
	if _, ok := l.s.chainID(sID); ok {
		if err := l.s.db.Update(func(tx *bolt.Tx) error {
			b, err := tx.CreateBucketIfNotExists([]byte(lID))
			if err != nil {
				return err
			}
			return b.Put(keyChainID, []byte(sID))
		}); err != nil {
			if acquired && !l.s.restoring {
				// Undo only the reference acquired by this attempt.
				l.s.mu.Lock()
				delete(l.s.refs, cacheKey)
				l.s.mu.Unlock()
				layer.ReleaseAndLog(l.s.opt.LayerStore, lay)
			}
			return err
		}
	}

	if owners == nil {
		owners = map[leaseResource]struct{}{}
		l.bySnapshot[cacheKey] = owners
	}
	if pending {
		l.promotePending(sID, cacheKey)
	}
	l.recordRef(lID, sID, cacheKey)

	return nil
}

func (l *sLM) recordRef(lID, sID, cacheKey string) {
	snapshots, ok := l.byLease[lID]
	if !ok {
		snapshots = map[string]string{}
		l.byLease[lID] = snapshots
	}
	snapshots[sID] = cacheKey
	owners := l.bySnapshot[cacheKey]
	if owners == nil {
		owners = map[leaseResource]struct{}{}
		l.bySnapshot[cacheKey] = owners
	}
	owners[leaseResource{leaseID: lID, snapshotID: sID}] = struct{}{}
}

func (l *sLM) pendingResource(sID string) bool {
	if _, ok := snapshot.ParseLayerSnapshotID(sID); !ok {
		if _, isChainID := l.s.chainID(sID); isChainID {
			return false
		}
	}
	var exists bool
	if err := l.s.db.View(func(tx *bolt.Tx) error {
		exists = tx.Bucket([]byte(sID)) != nil
		return nil
	}); err != nil {
		return false
	}
	return !exists
}

func (l *sLM) delRef(lID, sID string) error {
	snapshots := l.byLease[lID]
	cacheKey, tracked := snapshots[sID]
	if !tracked {
		return nil
	}
	if cacheKey == "" {
		lay, actualKey, _, err := l.s.getLayerWithRef(sID, true)
		if err != nil && !errors.Is(err, layer.ErrLayerDoesNotExist) {
			return err
		}
		if lay != nil {
			l.promotePending(sID, actualKey)
			cacheKey = actualKey
			snapshots = l.byLease[lID]
		}
	}
	owners := l.bySnapshot[cacheKey]
	owner := leaseResource{leaseID: lID, snapshotID: sID}
	lastSnapshotOwner := true
	for remaining := range owners {
		if remaining != owner && remaining.snapshotID == sID {
			lastSnapshotOwner = false
			break
		}
	}
	if cacheKey != "" && lastSnapshotOwner {
		if err := l.pruneChainID(sID); err != nil {
			return err
		}
	}
	if len(snapshots) == 1 {
		if err := l.pruneChainID(lID); err != nil {
			return err
		}
	}
	if cacheKey != "" && len(owners) == 1 {
		if err := l.s.remove(context.TODO(), cacheKey); err != nil {
			log.G(context.TODO()).WithError(err).Warnf("failed to remove snapshot %v", cacheKey)
			return err
		}
	}
	delete(owners, owner)
	if len(owners) == 0 {
		delete(l.bySnapshot, cacheKey)
	}
	delete(snapshots, sID)
	if len(snapshots) == 0 {
		delete(l.byLease, lID)
	}
	return nil
}

func (l *sLM) promotePending(sID, cacheKey string) {
	pending := l.bySnapshot[""]
	owners := l.bySnapshot[cacheKey]
	if owners == nil {
		owners = map[leaseResource]struct{}{}
		l.bySnapshot[cacheKey] = owners
	}
	for owner := range pending {
		if owner.snapshotID != sID {
			continue
		}
		delete(pending, owner)
		l.byLease[owner.leaseID][owner.snapshotID] = cacheKey
		owners[owner] = struct{}{}
	}
	if len(pending) == 0 {
		delete(l.bySnapshot, "")
	}
}

func (l *sLM) deleteLeaseBucket(lID string) error {
	return l.pruneChainID(lID)
}

func (l *sLM) pruneChainID(bucketName string) error {
	err := l.s.db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(bucketName))
		if b == nil {
			return nil
		}
		if err := b.Delete(keyChainID); err != nil {
			return err
		}
		if k, _ := b.Cursor().First(); k == nil {
			return tx.DeleteBucket([]byte(bucketName))
		}
		return nil
	})
	if errors.Is(err, berrors.ErrBucketNotFound) {
		return nil
	}
	if err != nil {
		log.G(context.TODO()).WithError(err).Warnf("failed to remove chain ID metadata from bucket %s", bucketName)
	}
	return err
}
