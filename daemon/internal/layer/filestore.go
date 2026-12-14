package layer

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/containerd/log"
	"github.com/docker/distribution"
	"github.com/moby/moby/v2/pkg/ioutils"
	"github.com/moby/sys/atomicwriter"
	"github.com/opencontainers/go-digest"
	"github.com/pkg/errors"
)

var supportedAlgorithms = []digest.Algorithm{
	digest.SHA256,
	// digest.SHA384, // Currently not used
	// digest.SHA512, // Currently not used
}

type fileMetadataStore struct {
	root string
}

type fileMetadataTransaction struct {
	store *fileMetadataStore
	ws    *atomicwriter.WriteSet
}

// newFSMetadataStore returns an instance of a metadata store
// which is backed by files on disk using the provided root
// as the root of metadata files.
func newFSMetadataStore(root string) (*fileMetadataStore, error) {
	if err := os.MkdirAll(root, 0o700); err != nil {
		return nil, err
	}
	return &fileMetadataStore{
		root: root,
	}, nil
}

func (fms *fileMetadataStore) getLayerDirectory(layer ChainID) string {
	return filepath.Join(fms.root, string(layer.Algorithm()), layer.Encoded())
}

func (fms *fileMetadataStore) getLayerFilename(layer ChainID, filename string) string {
	return filepath.Join(fms.getLayerDirectory(layer), filename)
}

func (fms *fileMetadataStore) getMountDirectory(mount string) string {
	return filepath.Join(fms.root, "mounts", mount)
}

func (fms *fileMetadataStore) getMountFilename(mount, filename string) string {
	return filepath.Join(fms.getMountDirectory(mount), filename)
}

func (fms *fileMetadataStore) StartTransaction() (*fileMetadataTransaction, error) {
	tmpDir := filepath.Join(fms.root, "tmp")
	if err := os.MkdirAll(tmpDir, 0o755); err != nil {
		return nil, err
	}
	ws, err := atomicwriter.NewWriteSet(tmpDir)
	if err != nil {
		return nil, err
	}

	return &fileMetadataTransaction{
		store: fms,
		ws:    ws,
	}, nil
}

func (fm *fileMetadataTransaction) SetSize(size int64) error {
	return fm.ws.WriteFile("size", []byte(strconv.FormatInt(size, 10)), 0o644)
}

func (fm *fileMetadataTransaction) SetParent(parent ChainID) error {
	return fm.ws.WriteFile("parent", []byte(parent.String()), 0o644)
}

func (fm *fileMetadataTransaction) SetDiffID(diff DiffID) error {
	return fm.ws.WriteFile("diff", []byte(diff.String()), 0o644)
}

func (fm *fileMetadataTransaction) SetCacheID(cacheID string) error {
	return fm.ws.WriteFile("cache-id", []byte(cacheID), 0o644)
}

func (fm *fileMetadataTransaction) SetDescriptor(ref distribution.Descriptor) error {
	jsonRef, err := json.Marshal(ref)
	if err != nil {
		return err
	}
	return fm.ws.WriteFile("descriptor.json", jsonRef, 0o644)
}

func (fm *fileMetadataTransaction) TarSplitWriter(compressInput bool) (io.WriteCloser, error) {
	f, err := fm.ws.FileWriter("tar-split.json.gz", os.O_TRUNC|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, err
	}
	var wc io.WriteCloser
	if compressInput {
		wc = gzip.NewWriter(f)
	} else {
		wc = f
	}

	return ioutils.NewWriteCloserWrapper(wc, func() error {
		wc.Close()
		return f.Close()
	}), nil
}

func (fm *fileMetadataTransaction) Commit(layer ChainID) error {
	finalDir := fm.store.getLayerDirectory(layer)
	if err := os.MkdirAll(filepath.Dir(finalDir), 0o755); err != nil {
		return err
	}

	return fm.ws.Commit(finalDir)
}

func (fm *fileMetadataTransaction) Cancel() error {
	return fm.ws.Cancel()
}

func (fm *fileMetadataTransaction) String() string {
	return fm.ws.String()
}

func (fms *fileMetadataStore) GetSize(layer ChainID) (int64, error) {
	filename := fms.getLayerFilename(layer, "size")
	content, err := os.ReadFile(filename)
	if err != nil {
		return 0, err
	}

	size, err := strconv.ParseInt(string(content), 10, 64)
	if err != nil {
		return 0, &os.PathError{Op: "parse", Path: filename, Err: err}
	}

	return size, nil
}

func (fms *fileMetadataStore) GetParent(layer ChainID) (ChainID, error) {
	filename := fms.getLayerFilename(layer, "parent")
	content, err := os.ReadFile(filename)
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", err
	}

	dgst, err := digest.Parse(strings.TrimSpace(string(content)))
	if err != nil {
		return "", &os.PathError{Op: "parse", Path: filename, Err: err}
	}

	return dgst, nil
}

func (fms *fileMetadataStore) GetDiffID(layer ChainID) (DiffID, error) {
	filename := fms.getLayerFilename(layer, "diff")
	content, err := os.ReadFile(filename)
	if err != nil {
		return "", err
	}

	dgst, err := digest.Parse(strings.TrimSpace(string(content)))
	if err != nil {
		return "", &os.PathError{Op: "parse", Path: filename, Err: err}
	}

	return dgst, nil
}

func (fms *fileMetadataStore) GetCacheID(layer ChainID) (string, error) {
	filename := fms.getLayerFilename(layer, "cache-id")
	contentBytes, err := os.ReadFile(filename)
	if err != nil {
		return "", err
	}

	content := strings.TrimSpace(string(contentBytes))
	if content == "" {
		return "", &os.PathError{Op: "validate", Path: filename, Err: errors.New("empty cache ID")}
	}

	return content, nil
}

func (fms *fileMetadataStore) GetDescriptor(layer ChainID) (distribution.Descriptor, error) {
	filename := fms.getLayerFilename(layer, "descriptor.json")
	content, err := os.ReadFile(filename)
	if err != nil {
		if os.IsNotExist(err) {
			// only return empty descriptor to represent what is stored
			return distribution.Descriptor{}, nil
		}
		return distribution.Descriptor{}, err
	}

	var ref distribution.Descriptor
	if err := json.Unmarshal(content, &ref); err != nil {
		return distribution.Descriptor{}, &os.PathError{Op: "parse", Path: filename, Err: err}
	}
	return ref, nil
}

func (fms *fileMetadataStore) TarSplitReader(layer ChainID) (io.ReadCloser, error) {
	filename := fms.getLayerFilename(layer, "tar-split.json.gz")
	fz, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	f, err := gzip.NewReader(fz)
	if err != nil {
		_ = fz.Close()
		return nil, &os.PathError{Op: "decompress", Path: filename, Err: err}
	}

	return ioutils.NewReadCloserWrapper(f, func() error {
		_ = f.Close()
		return fz.Close()
	}), nil
}

func (fms *fileMetadataStore) SetMountID(mount string, mountID string) error {
	if err := os.MkdirAll(fms.getMountDirectory(mount), 0o755); err != nil {
		return err
	}
	return os.WriteFile(fms.getMountFilename(mount, "mount-id"), []byte(mountID), 0o644)
}

func (fms *fileMetadataStore) SetInitID(mount string, init string) error {
	if err := os.MkdirAll(fms.getMountDirectory(mount), 0o755); err != nil {
		return err
	}
	return os.WriteFile(fms.getMountFilename(mount, "init-id"), []byte(init), 0o644)
}

func (fms *fileMetadataStore) SetMountParent(mount string, parent ChainID) error {
	if err := os.MkdirAll(fms.getMountDirectory(mount), 0o755); err != nil {
		return err
	}
	return os.WriteFile(fms.getMountFilename(mount, "parent"), []byte(parent.String()), 0o644)
}

func (fms *fileMetadataStore) GetMountID(mount string) (string, error) {
	filename := fms.getMountFilename(mount, "mount-id")
	contentBytes, err := os.ReadFile(filename)
	if err != nil {
		return "", err
	}

	id, err := parseID(contentBytes)
	if err != nil {
		return "", &os.PathError{Op: "parse", Path: filename, Err: fmt.Errorf("invalid mount ID: %w", err)}
	}
	return id, nil
}

func (fms *fileMetadataStore) GetInitID(mount string) (string, error) {
	filename := fms.getMountFilename(mount, "init-id")
	contentBytes, err := os.ReadFile(filename)
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", err
	}

	id, err := parseID(contentBytes)
	if err != nil {
		return "", &os.PathError{Op: "parse", Path: filename, Err: fmt.Errorf("invalid init ID: %w", err)}
	}
	return id, nil
}

func (fms *fileMetadataStore) GetMountParent(mount string) (ChainID, error) {
	filename := fms.getMountFilename(mount, "parent")
	content, err := os.ReadFile(filename)
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", err
	}

	dgst, err := digest.Parse(strings.TrimSpace(string(content)))
	if err != nil {
		return "", &os.PathError{Op: "parse", Path: filename, Err: err}
	}

	return dgst, nil
}

func (fms *fileMetadataStore) getOrphan() ([]roLayer, error) {
	var orphanLayers []roLayer
	for _, algorithm := range supportedAlgorithms {
		fileInfos, err := os.ReadDir(filepath.Join(fms.root, string(algorithm)))
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, err
		}

		for _, fi := range fileInfos {
			if !fi.IsDir() || !strings.HasSuffix(fi.Name(), "-removing") {
				continue
			}
			// At this stage, fi.Name value looks like <digest>-<random>-removing
			// Split on '-' to get the digest value.
			nameSplit := strings.Split(fi.Name(), "-")
			dgst := digest.NewDigestFromEncoded(algorithm, nameSplit[0])
			if err := dgst.Validate(); err != nil {
				log.G(context.TODO()).WithFields(log.Fields{
					"error":  err,
					"digest": dgst,
				}).Debug("ignoring invalid digest")
				continue
			}

			chainFile := filepath.Join(fms.root, string(algorithm), fi.Name(), "cache-id")
			contentBytes, err := os.ReadFile(chainFile)
			if err != nil {
				if !os.IsNotExist(err) {
					log.G(context.TODO()).WithFields(log.Fields{
						"error":  err,
						"digest": dgst,
						"file":   chainFile,
					}).Error("failed to read cache ID")
				}
				continue
			}
			cacheID := strings.TrimSpace(string(contentBytes))
			if cacheID == "" {
				log.G(context.TODO()).WithFields(log.Fields{
					"digest": dgst,
					"file":   chainFile,
				}).Error("empty cache ID")
				continue
			}

			orphanLayers = append(orphanLayers, roLayer{
				chainID: dgst,
				cacheID: cacheID,
			})
		}
	}

	return orphanLayers, nil
}

func (fms *fileMetadataStore) List() ([]ChainID, []string, error) {
	var ids []ChainID
	for _, algorithm := range supportedAlgorithms {
		fileInfos, err := os.ReadDir(filepath.Join(fms.root, string(algorithm)))
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, nil, err
		}

		for _, fi := range fileInfos {
			if fi.IsDir() && fi.Name() != "mounts" {
				dgst := digest.NewDigestFromEncoded(algorithm, fi.Name())
				if err := dgst.Validate(); err != nil {
					log.G(context.TODO()).WithFields(log.Fields{
						"error":  err,
						"digest": dgst,
						"dir":    filepath.Join(fms.root, string(algorithm), fi.Name()),
					}).Debug("ignoring invalid digest")
				} else {
					ids = append(ids, dgst)
				}
			}
		}
	}

	fileInfos, err := os.ReadDir(filepath.Join(fms.root, "mounts"))
	if err != nil {
		if os.IsNotExist(err) {
			return ids, []string{}, nil
		}
		return nil, nil, err
	}

	var mounts []string
	for _, fi := range fileInfos {
		if fi.IsDir() {
			mounts = append(mounts, fi.Name())
		}
	}

	return ids, mounts, nil
}

// Remove layerdb folder if that is marked for removal
func (fms *fileMetadataStore) Remove(layer ChainID, cache string) error {
	dgst := layer
	files, err := os.ReadDir(filepath.Join(fms.root, string(dgst.Algorithm())))
	if err != nil {
		return err
	}
	for _, f := range files {
		if !strings.HasSuffix(f.Name(), "-removing") || !strings.HasPrefix(f.Name(), dgst.Encoded()) {
			continue
		}

		// Make sure that we only remove layerdb folder which points to
		// requested cacheID
		dir := filepath.Join(fms.root, string(dgst.Algorithm()), f.Name())
		chainFile := filepath.Join(dir, "cache-id")
		contentBytes, err := os.ReadFile(chainFile)
		if err != nil {
			log.G(context.TODO()).WithFields(log.Fields{
				"error": err,
				"file":  chainFile,
			}).Error("failed to read cache ID")
			continue
		}
		cacheID := strings.TrimSpace(string(contentBytes))
		if cacheID != cache {
			continue
		}
		if err := os.RemoveAll(dir); err != nil {
			log.G(context.TODO()).WithFields(log.Fields{
				"error": err,
				"dir":   dir,
			}).Error("failed to remove layer directory")
			continue
		}
		log.G(context.TODO()).WithField("dir", dir).Debug("removed layer directory")
	}
	return nil
}

func (fms *fileMetadataStore) RemoveMount(mount string) error {
	return os.RemoveAll(fms.getMountDirectory(mount))
}

// parseID parses a mount or init ID, ignoring surrounding whitespace.
// A valid ID consists of 64 lowercase hexadecimal characters,
// optionally followed by "-init".
func parseID(content []byte) (string, error) {
	id := strings.TrimSpace(string(content))
	value := strings.TrimSuffix(id, "-init")
	if len(value) != 64 {
		return "", errors.Errorf("invalid ID length: expected 64 hexadecimal characters, got %d", len(value))
	}
	for _, c := range value {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return "", errors.Errorf("invalid hexadecimal character %q in ID", c)
		}
	}
	return id, nil
}
