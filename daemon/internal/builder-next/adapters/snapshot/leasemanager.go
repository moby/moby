package snapshot

import (
	"context"
	"errors"
	"sync"

	"github.com/containerd/containerd/v2/core/leases"
	cerrdefs "github.com/containerd/errdefs"
	"github.com/containerd/log"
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

	snapshots, tracked := l.byLease[lease.ID]
	if err := l.manager.Delete(ctx, lease, opts...); err != nil && (!errors.Is(err, cerrdefs.ErrNotFound) || !tracked) {
		return err
	}
	var retErr error
	for sID := range snapshots {
		retErr = errors.Join(retErr, l.delRef(lease.ID, sID))
	}
	return retErr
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
	var acquired layer.Layer
	cacheKey, err := l.addRef(lease.ID, resource.ID, &acquired)
	if err != nil {
		keepRef := alreadyAdded
		if !alreadyAdded {
			if derr := l.manager.DeleteResource(ctx, lease, resource); derr != nil {
				log.G(ctx).WithError(derr).Warnf("failed to roll back resource %s on lease %s", resource.ID, lease.ID)
				keepRef = true
			}
		}
		if keepRef {
			if acquired != nil {
				l.s.mu.Lock()
				if _, ok := l.s.refs[cacheKey]; !ok {
					l.s.refs[cacheKey] = acquired
					acquired = nil
				}
				l.s.mu.Unlock()
			}
			if acquired != nil {
				layer.ReleaseAndLog(l.s.opt.LayerStore, acquired)
			}
			l.recordRef(lease.ID, resource.ID, cacheKey)
		} else if acquired != nil {
			layer.ReleaseAndLog(l.s.opt.LayerStore, acquired)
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

func (l *sLM) addRef(lID, sID string, acquiredLayer *layer.Layer) (string, error) {
	if snapshots, ok := l.byLease[lID]; ok {
		if cacheKey, ok := snapshots[sID]; ok && cacheKey != "" {
			return cacheKey, nil
		}
	}

	// Retain the layer and persist the metadata before recording the lease,
	// so that a failure is not reported as a successful lease.
	var lay layer.Layer
	var acquired bool
	var err error
	var leaseID *string
	if _, ok := l.s.chainID(sID); ok {
		leaseID = &lID
	}
	var actualKey string
	lay, actualKey, acquired, err = l.s.getLayerWithRef(sID, true, leaseID)
	if acquired && acquiredLayer != nil {
		*acquiredLayer = lay
	}
	if err != nil {
		if errors.Is(err, layer.ErrLayerDoesNotExist) && l.pendingResource(sID) {
			l.recordRef(lID, sID, "")
			return "", nil
		}
		return actualKey, err
	}
	if lay == nil && l.pendingResource(sID) {
		l.recordRef(lID, sID, "")
		return "", nil
	}
	cacheKey := actualKey
	l.promotePending(sID, cacheKey)
	l.recordRef(lID, sID, cacheKey)

	return cacheKey, nil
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
	if l.s.restoring {
		return false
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
	var acquired layer.Layer
	if cacheKey == "" {
		lay, actualKey, acquiredRef, err := l.s.getLayerWithRef(sID, true, nil)
		if err != nil && !errors.Is(err, layer.ErrLayerDoesNotExist) {
			return err
		}
		if lay != nil {
			if acquiredRef {
				acquired = lay
			}
			l.promotePending(sID, actualKey)
			cacheKey = actualKey
			snapshots = l.byLease[lID]
		} else {
			var exists bool
			if err := l.s.db.View(func(tx *bolt.Tx) error {
				exists = tx.Bucket([]byte(sID)) != nil
				return nil
			}); err != nil {
				return err
			}
			if exists {
				cacheKey = sID
			}
		}
	}
	owner := leaseResource{leaseID: lID, snapshotID: sID}
	ownersKey := cacheKey
	owners := l.bySnapshot[ownersKey]
	if _, ok := owners[owner]; !ok {
		ownersKey = ""
		owners = l.bySnapshot[ownersKey]
	}
	lastSnapshotOwner := true
	for remaining := range owners {
		if remaining != owner && remaining.snapshotID == sID {
			lastSnapshotOwner = false
			break
		}
	}
	if lastSnapshotOwner && sID != cacheKey {
		if _, leaseExists := l.byLease[sID]; !leaseExists {
			if err := l.deleteBucketIfExists(sID); err != nil {
				return err
			}
		}
	} else if lastSnapshotOwner {
		if err := l.pruneChainID(sID); err != nil {
			return err
		}
	}
	otherAliasOwner := false
	for _, remainingOwners := range l.bySnapshot {
		for remaining := range remainingOwners {
			if remaining != owner && remaining.snapshotID == lID {
				otherAliasOwner = true
				break
			}
		}
		if otherAliasOwner {
			break
		}
	}
	if len(snapshots) == 1 && !otherAliasOwner {
		var err error
		if lID == sID && cacheKey != lID {
			err = l.deleteBucketIfExists(lID)
		} else {
			err = l.pruneChainID(lID)
		}
		if err != nil {
			return err
		}
	}
	removeLayer := cacheKey != "" && len(owners) == 1
	if removeLayer {
		if err := l.s.remove(context.TODO(), cacheKey); err != nil {
			log.G(context.TODO()).WithError(err).Warnf("failed to remove snapshot %v", cacheKey)
			return err
		}
	} else if acquired != nil {
		l.s.mu.Lock()
		if current, ok := l.s.refs[cacheKey]; !ok {
			l.s.refs[cacheKey] = acquired
			acquired = nil
		} else if current == acquired {
			acquired = nil
		}
		l.s.mu.Unlock()
		if acquired != nil {
			layer.ReleaseAndLog(l.s.opt.LayerStore, acquired)
		}
	} else if cacheKey == sID && cacheKey != "" && len(owners) == 0 {
		if err := l.s.remove(context.TODO(), cacheKey); err != nil {
			return err
		}
	}
	delete(owners, owner)
	if len(owners) == 0 {
		delete(l.bySnapshot, ownersKey)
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
		resolved := cacheKey
		if owner.snapshotID != sID {
			var err error
			resolved, err = l.s.resolveLayerKey(owner.snapshotID)
			if err != nil {
				continue
			}
		}
		if resolved != cacheKey {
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

func (l *sLM) deleteBucketIfExists(name string) error {
	return l.s.db.Update(func(tx *bolt.Tx) error {
		if tx.Bucket([]byte(name)) == nil {
			return nil
		}
		return tx.DeleteBucket([]byte(name))
	})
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
