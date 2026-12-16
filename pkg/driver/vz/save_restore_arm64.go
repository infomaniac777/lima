// SPDX-FileCopyrightText: Copyright The Lima Authors
// SPDX-License-Identifier: Apache-2.0

//go:build darwin && arm64 && !no_vz

package vz

import (
	"errors"
	"fmt"
	"os"
	"runtime"

	"github.com/Code-Hex/vz/v4"
	"github.com/coreos/go-semver/semver"
	"github.com/sirupsen/logrus"

	"github.com/lima-vm/lima/v2/pkg/osutil"
)

func canSuspend() bool {
	ver, err := osutil.ProductVersion()
	if err != nil {
		return false
	}
	return !ver.LessThan(*semver.New("14.0.0"))
}

func saveVM(machine *virtualMachineWrapper, statePath string) error {
	if !canSuspend() {
		return fmt.Errorf("suspend is not supported on vz driver for %s on this macOS version (requires macOS 14+)", runtime.GOARCH)
	}
	if machine == nil || machine.VirtualMachine == nil {
		return errors.New("vz machine is not running")
	}
	if !machine.CanPause() {
		return errors.New("vz machine cannot be paused in its current state")
	}
	// SaveMachineStateToPath fails if the destination file already exists.
	if err := os.Remove(statePath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("failed to remove stale machine state %#q: %w", statePath, err)
	}

	logrus.Info("Pausing VZ machine")
	if err := machine.Pause(); err != nil {
		return fmt.Errorf("failed to pause vz machine: %w", err)
	}

	logrus.Infof("Saving VZ machine state to %#q", statePath)
	if err := machine.SaveMachineStateToPath(statePath); err != nil {
		if resumeErr := machine.Resume(); resumeErr != nil {
			logrus.WithError(resumeErr).Error("Failed to resume VZ machine after save failure")
		}
		return fmt.Errorf("failed to save vz machine state: %w", err)
	}

	if !machine.CanStop() {
		if resumeErr := machine.Resume(); resumeErr != nil {
			logrus.WithError(resumeErr).Error("Failed to resume VZ machine after CanStop check failed")
		}
		_ = os.Remove(statePath)
		return errors.New("vz machine cannot be stopped after saving state")
	}

	logrus.Info("Stopping VZ machine after saving state")
	if err := machine.Stop(); err != nil {
		return fmt.Errorf("failed to stop vz machine after saving state: %w", err)
	}
	return nil
}

func restoreVM(machine *vz.VirtualMachine, statePath string) error {
	if !canSuspend() {
		return fmt.Errorf("restore is not supported on vz driver for %s on this macOS version (requires macOS 14+)", runtime.GOARCH)
	}
	logrus.Infof("Restoring VZ machine state from %#q", statePath)
	if err := machine.RestoreMachineStateFromURL(statePath); err != nil {
		return fmt.Errorf("failed to restore vz machine state from %#q: %w", statePath, err)
	}
	if err := machine.Resume(); err != nil {
		return fmt.Errorf("failed to resume restored vz machine: %w", err)
	}
	if err := os.Remove(statePath); err != nil && !errors.Is(err, os.ErrNotExist) {
		logrus.WithError(err).Warnf("Failed to remove restored machine state file %#q", statePath)
	}
	return nil
}
