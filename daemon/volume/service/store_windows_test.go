package service

import (
	"errors"
	"testing"

	"github.com/moby/locker"
	volumetestutils "github.com/moby/moby/v2/daemon/volume/testutils"
	"gotest.tools/v3/assert"
)

func TestFindUnlocksNormalizedVolumeName(t *testing.T) {
	for _, tc := range []struct {
		name       string
		conflict   bool
		wantVolume bool
	}{
		{name: "listed volume", wantVolume: true},
		{name: "conflicting driver", conflict: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, cleanup := setupTest(t)
			defer cleanup()

			listedDriver := volumetestutils.NewFakeDriver("listed")
			assert.Assert(t, s.drivers.Register(listedDriver, "listed"))
			_, err := listedDriver.Create("MiXeD", nil)
			assert.NilError(t, err)

			if tc.conflict {
				storedDriver := volumetestutils.NewFakeDriver("stored")
				stored, err := storedDriver.Create("mixed", nil)
				assert.NilError(t, err)
				s.setNamed(stored, "")
			}

			volumes, _, err := s.Find(t.Context(), ByDriver("listed"))
			assert.NilError(t, err)
			assert.Equal(t, len(volumes) == 1, tc.wantVolume)
			assert.Assert(t, errors.Is(s.locks.Unlock("mixed"), locker.ErrNoSuchLock), "Find left the normalized volume name locked")
		})
	}
}
