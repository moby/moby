//go:build windows

package windows

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"

	"github.com/Microsoft/hcsshim"
	"github.com/Microsoft/hcsshim/hcn"
	"github.com/containerd/log"
	winapi "golang.org/x/sys/windows"
)

type containerNamespaceCache struct {
	namespaces map[string]string
	sync.Mutex
}

func newContainerNamespaceCache() *containerNamespaceCache {
	return &containerNamespaceCache{namespaces: map[string]string{}}
}

func (c *containerNamespaceCache) get(containerID string) string {
	if containerID == "" {
		return ""
	}
	c.Lock()
	defer c.Unlock()
	return c.namespaces[containerID]
}

func (c *containerNamespaceCache) set(containerID, namespaceID string) {
	if containerID == "" || namespaceID == "" {
		return
	}
	c.Lock()
	defer c.Unlock()
	c.namespaces[containerID] = namespaceID
}

func (c *containerNamespaceCache) deleteIfEqual(containerID, namespaceID string) {
	if containerID == "" || namespaceID == "" {
		return
	}
	c.Lock()
	defer c.Unlock()
	if c.namespaces[containerID] == namespaceID {
		delete(c.namespaces, containerID)
	}
}

// joinHCNEndpoint attaches the endpoint and persists its container association
// so later detach and daemon restore operations can recover the namespace.
func (d *driver) joinHCNEndpoint(endpoint *hnsEndpoint) error {
	if err := d.addHCNEndpoint(
		endpoint.sandboxID,
		endpoint.profileID,
		d.containerNamespaceID,
		containerExists,
		hcn.AddNamespaceEndpoint,
		hcn.RemoveNamespaceEndpoint,
		syncHCNNamespace,
	); err != nil {
		return err
	}
	return storeJoinedEndpoint(
		endpoint,
		func() error { return d.storeUpdate(endpoint) },
		func() error { return d.detachHCNEndpoint(endpoint) },
	)
}

// leaveHCNEndpoint detaches the endpoint before clearing its persisted
// container association, leaving enough state to retry a failed detach.
func (d *driver) leaveHCNEndpoint(endpoint *hnsEndpoint) error {
	if err := d.detachHCNEndpoint(endpoint); err != nil {
		return err
	}
	return storeLeftEndpoint(endpoint, func() error { return d.storeUpdate(endpoint) })
}

// deleteHCNEndpoint removes the HCN and HNS resources before dropping the
// driver's local endpoint state.
func (d *driver) deleteHCNEndpoint(n *hnsNetwork, ep *hnsEndpoint, eid string) error {
	if err := detachAndDeleteHCNEndpoint(ep, d.detachHCNEndpoint, func(endpointID string) error {
		_, err := hcsshim.HNSEndpointRequest(http.MethodDelete, endpointID, "")
		return err
	}); err != nil {
		return err
	}

	if n.config.Type == "l2bridge" || n.config.Type == "l2tunnel" {
		ReleasePorts(n.pa, ep.portMapping)
	}

	n.Lock()
	delete(n.endpoints, eid)
	n.Unlock()

	if err := d.storeDelete(ep); err != nil {
		log.G(context.TODO()).Warnf("Failed to remove bridge endpoint %.7s from store: %v", ep.id, err)
	}
	return nil
}

// detachAndDeleteHCNEndpoint keeps the external operations injectable so their
// ordering and failure handling can be tested without HNS.
func detachAndDeleteHCNEndpoint(ep *hnsEndpoint, detach func(*hnsEndpoint) error, deleteEndpoint func(string) error) error {
	if ep.sandboxID != "" {
		if err := detach(ep); err != nil {
			return err
		}
	}
	if err := deleteEndpoint(ep.profileID); err != nil && !isHNSEndpointNotFound(err) {
		return err
	}
	return nil
}

func storeJoinedEndpoint(endpoint *hnsEndpoint, store, rollback func() error) error {
	if err := store(); err != nil {
		rollbackErr := rollback()
		if rollbackErr == nil {
			endpoint.sandboxID = ""
		}
		return errors.Join(
			fmt.Errorf("failed to save endpoint %.7s to store: %w", endpoint.id, err),
			rollbackErr,
		)
	}
	return nil
}

func (d *driver) addHCNEndpoint(
	containerID,
	endpointID string,
	namespaceID func(string) (string, error),
	containerExists func(string) (bool, error),
	addEndpoint,
	removeEndpoint func(string, string) error,
	syncNamespace func(string) error,
) error {
	nsID, err := namespaceID(containerID)
	if err != nil {
		// The initial Join runs before runhcs creates the container or utility VM.
		// In that case, runhcs attaches the endpoint when it creates the task.
		exists, existsErr := containerExists(containerID)
		if existsErr != nil {
			return errors.Join(err, existsErr)
		}
		if !exists {
			return nil
		}
		return err
	}

	if err := addEndpoint(nsID, endpointID); err != nil {
		return err
	}
	if err := syncNamespace(nsID); err != nil {
		return errors.Join(err, removeEndpoint(nsID, endpointID))
	}
	return nil
}

func syncHCNNamespace(namespaceID string) error {
	namespace, err := hcn.GetNamespaceByID(namespaceID)
	if err != nil {
		return err
	}
	return namespace.Sync()
}

func containerExists(containerID string) (bool, error) {
	return containerOrUtilityVMExists(containerID, computeSystemExists)
}

func containerOrUtilityVMExists(containerID string, systemExists func(string) (bool, error)) (bool, error) {
	for _, computeSystemID := range []string{containerID, containerID + "@vm"} {
		exists, err := systemExists(computeSystemID)
		if err != nil {
			return false, err
		}
		if exists {
			return true, nil
		}
	}
	return false, nil
}

func computeSystemExists(computeSystemID string) (bool, error) {
	container, err := hcsshim.OpenContainer(computeSystemID)
	if err != nil {
		if hcsshim.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	_ = container.Close()
	return true, nil
}

// containerNamespaceID returns the HCN namespace for a container. Existing
// endpoints are authoritative; the cache bridges the period after the
// container's last endpoint is detached.
func (d *driver) containerNamespaceID(containerID string) (string, error) {
	endpoints, err := hcsshim.HNSListEndpointRequest()
	if err != nil {
		return "", err
	}
	namespaceID, err := d.liveContainerNamespaceID(endpoints, containerID)
	if err != nil {
		return "", err
	}
	if namespaceID != "" {
		return namespaceID, nil
	}

	return d.cachedContainerNamespaceID(containerID, hcn.GetNamespaceByID)
}

func (d *driver) cachedContainerNamespaceID(containerID string, getNamespace func(string) (*hcn.HostComputeNamespace, error)) (string, error) {
	namespaceID := d.containerNamespaces.get(containerID)
	if namespaceID == "" {
		return "", fmt.Errorf("failed to find network namespace for container %s", containerID)
	}
	if _, err := getNamespace(namespaceID); err != nil {
		if isHCNNotFound(err) {
			d.containerNamespaces.deleteIfEqual(containerID, namespaceID)
			return "", fmt.Errorf("cached network namespace %s for container %s is no longer valid: %w", namespaceID, containerID, err)
		}
		return "", fmt.Errorf("failed to query cached network namespace %s for container %s: %w", namespaceID, containerID, err)
	}
	return namespaceID, nil
}

func (d *driver) liveContainerNamespaceID(endpoints []hcsshim.HNSEndpoint, containerID string) (string, error) {
	namespaceID, err := findContainerNamespaceID(endpoints, containerID)
	if err != nil {
		return "", err
	}
	if namespaceID != "" {
		d.containerNamespaces.set(containerID, namespaceID)
	}
	return namespaceID, nil
}

func findContainerNamespaceID(endpoints []hcsshim.HNSEndpoint, containerID string) (string, error) {
	var namespaceID string
	for _, endpoint := range endpoints {
		if endpoint.Namespace != nil && endpoint.Namespace.ID != "" && slices.Contains(endpoint.SharedContainers, containerID) {
			if namespaceID != "" && namespaceID != endpoint.Namespace.ID {
				return "", fmt.Errorf("multiple network namespaces found for container %s", containerID)
			}
			namespaceID = endpoint.Namespace.ID
		}
	}
	return namespaceID, nil
}

func (d *driver) detachHCNEndpoint(endpoint *hnsEndpoint) error {
	err := d.removeHCNEndpoint(
		endpoint.sandboxID,
		endpoint.profileID,
		hcsshim.GetHNSEndpointByID,
		hcn.RemoveNamespaceEndpoint,
		hcn.GetNamespaceByID,
		syncHCNNamespace,
	)
	if err != nil {
		// If container doesn't exists in hcs, do not throw error for hot add/remove
		if err != hcsshim.ErrComputeSystemDoesNotExist {
			return err
		}
	}
	return nil
}

func storeLeftEndpoint(endpoint *hnsEndpoint, store func() error) error {
	containerID := endpoint.sandboxID
	endpoint.sandboxID = ""
	if err := store(); err != nil {
		endpoint.sandboxID = containerID
		return fmt.Errorf("failed to save endpoint %.7s to store: %w", endpoint.id, err)
	}
	return nil
}

func (d *driver) removeHCNEndpoint(
	containerID,
	endpointID string,
	getEndpoint func(string) (*hcsshim.HNSEndpoint, error),
	removeEndpoint func(string, string) error,
	getNamespace func(string) (*hcn.HostComputeNamespace, error),
	syncNamespace func(string) error,
) error {
	endpoint, err := getEndpoint(endpointID)
	if err != nil {
		if isHNSEndpointNotFound(err) {
			return d.syncOrDeleteCachedNamespace(containerID, getNamespace, syncNamespace)
		}
		return err
	}
	if endpoint.Namespace == nil || endpoint.Namespace.ID == "" {
		if containerID == "" {
			return nil
		}
		return d.syncOrDeleteCachedNamespace(containerID, getNamespace, syncNamespace)
	}
	if containerID == "" && len(endpoint.SharedContainers) == 1 {
		containerID = endpoint.SharedContainers[0]
	}

	namespaceID := endpoint.Namespace.ID
	d.containerNamespaces.set(containerID, namespaceID)
	if err := removeEndpoint(namespaceID, endpointID); err != nil {
		if isHCNNotFound(err) {
			if containerID == "" {
				return ignoreHCNNotFound(syncNamespace(namespaceID))
			}
			return d.syncOrDeleteCachedNamespace(containerID, getNamespace, syncNamespace)
		}
		return err
	}
	if err := syncNamespace(namespaceID); err != nil {
		if isHCNNotFound(err) {
			return d.syncOrDeleteCachedNamespace(containerID, getNamespace, syncNamespace)
		}
		return err
	}
	return nil
}

func ignoreHCNNotFound(err error) error {
	if isHCNNotFound(err) {
		return nil
	}
	return err
}

func (d *driver) syncOrDeleteCachedNamespace(
	containerID string,
	getNamespace func(string) (*hcn.HostComputeNamespace, error),
	syncNamespace func(string) error,
) error {
	namespaceID := d.containerNamespaces.get(containerID)
	if namespaceID == "" {
		return nil
	}
	if _, err := getNamespace(namespaceID); err != nil {
		if isHCNNotFound(err) {
			d.containerNamespaces.deleteIfEqual(containerID, namespaceID)
			return nil
		}
		return err
	}
	if err := syncNamespace(namespaceID); err != nil {
		if isHCNNotFound(err) {
			d.containerNamespaces.deleteIfEqual(containerID, namespaceID)
			return nil
		}
		return err
	}
	return nil
}

func isHCNNotFound(err error) bool {
	return hcn.IsNotFoundError(err) ||
		hcn.IsElementNotFoundError(err) ||
		hasWindowsErrorCode(err, winapi.Errno(winapi.HCN_E_ENDPOINT_NOT_FOUND))
}

func isHNSEndpointNotFound(err error) bool {
	if hcsshim.IsNotExist(err) || strings.EqualFold(err.Error(), errNotFound) {
		return true
	}
	return hasWindowsErrorCode(
		err,
		winapi.Errno(winapi.ERROR_NOT_FOUND),
		winapi.Errno(winapi.HCN_E_ENDPOINT_NOT_FOUND),
	)
}

func hasWindowsErrorCode(err error, codes ...winapi.Errno) bool {
	matches := func(err error) bool {
		for _, code := range codes {
			if errors.Is(err, code) {
				return true
			}
		}
		return false
	}

	var hcnErr *hcn.HcnError
	if errors.As(err, &hcnErr) && hcnErr.HcsError != nil && matches(hcnErr.Err) {
		return true
	}
	var hcsErr *hcsshim.HcsError
	return errors.As(err, &hcsErr) && hcsErr != nil && matches(hcsErr.Err)
}
