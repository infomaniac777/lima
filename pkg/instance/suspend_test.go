// SPDX-FileCopyrightText: Copyright The Lima Authors
// SPDX-License-Identifier: Apache-2.0

package instance

import (
	"testing"

	"gotest.tools/v3/assert"

	"github.com/lima-vm/lima/v2/pkg/limatype"
)

func TestSuspendRequiresRunningStatus(t *testing.T) {
	for _, status := range []limatype.Status{limatype.StatusStopped, limatype.StatusSuspended, limatype.StatusBroken} {
		inst := &limatype.Instance{
			Name:   "test",
			Dir:    t.TempDir(),
			Status: status,
		}
		err := Suspend(t.Context(), inst)
		assert.ErrorContains(t, err, "expected status")
	}
}
