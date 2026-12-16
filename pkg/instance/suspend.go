// SPDX-FileCopyrightText: Copyright The Lima Authors
// SPDX-License-Identifier: Apache-2.0

package instance

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"time"

	"github.com/sirupsen/logrus"

	hostagentclient "github.com/lima-vm/lima/v2/pkg/hostagent/api/client"
	"github.com/lima-vm/lima/v2/pkg/limatype"
	"github.com/lima-vm/lima/v2/pkg/limatype/filenames"
	"github.com/lima-vm/lima/v2/pkg/store"
)

// Suspend saves the running instance's VM state to disk and stops the hostagent/driver processes.
func Suspend(ctx context.Context, inst *limatype.Instance) error {
	if inst.Status != limatype.StatusRunning {
		return fmt.Errorf("expected status %#q, got %#q", limatype.StatusRunning, inst.Status)
	}

	haSock := filepath.Join(inst.Dir, filenames.HostAgentSock)
	haClient, err := hostagentclient.NewHostAgentClient(haSock)
	if err != nil {
		return fmt.Errorf("failed to connect to %#q: %w", haSock, err)
	}

	begin := time.Now()
	if err := haClient.Suspend(ctx); err != nil {
		return err
	}

	logrus.Info("Waiting for the host agent and the driver processes to suspend")
	if err := waitForHostAgentTermination(ctx, inst, begin); err != nil {
		return err
	}

	return waitForInstanceSuspended(ctx, inst)
}

func waitForInstanceSuspended(ctx context.Context, inst *limatype.Instance) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()

	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			updatedInst, err := store.Inspect(ctx, inst.Name)
			if err != nil {
				return fmt.Errorf("failed to inspect instance status: %w", err)
			}
			switch updatedInst.Status {
			case limatype.StatusSuspended:
				logrus.Infof("The instance %s is suspended", updatedInst.Name)
				return nil
			case limatype.StatusStopped, limatype.StatusBroken:
				return fmt.Errorf("instance %s failed to suspend (status %#q)", updatedInst.Name, updatedInst.Status)
			}
		case <-ctx.Done():
			return errors.New("timed out waiting for instance to suspend after 3 minutes")
		}
	}
}
