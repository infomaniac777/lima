// SPDX-FileCopyrightText: Copyright The Lima Authors
// SPDX-License-Identifier: Apache-2.0

package hostagent

import (
	"os"
	"path/filepath"
	"testing"

	"gotest.tools/v3/assert"

	"github.com/lima-vm/lima/v2/pkg/limatype"
	"github.com/lima-vm/lima/v2/pkg/limatype/filenames"
)

func TestLoadPinnedYAMLIfChanged(t *testing.T) {
	dir := t.TempDir()
	origYAML := []byte("cpus: 2\nimages:\n- location: https://example.com/image.qcow2\n")
	assert.NilError(t, os.WriteFile(filepath.Join(dir, filenames.LimaYAML), origYAML, 0o600))
	assert.NilError(t, pinLimaYAML(dir))

	// Modified lima.yaml after suspend should fall back to the pinned cpus: 2 config.
	assert.NilError(t, os.WriteFile(filepath.Join(dir, filenames.LimaYAML), []byte("cpus: 4\nimages:\n- location: https://example.com/image.qcow2\n"), 0o600))

	inst := &limatype.Instance{
		Dir:    dir,
		Config: &limatype.LimaYAML{CPUs: new(4)},
	}
	assert.NilError(t, loadPinnedYAMLIfChanged(t.Context(), inst))
	assert.Equal(t, *inst.Config.CPUs, 2)
}
