// SPDX-FileCopyrightText: Copyright The Lima Authors
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"errors"

	"github.com/spf13/cobra"

	"github.com/lima-vm/lima/v2/pkg/instance"
	"github.com/lima-vm/lima/v2/pkg/networks/reconcile"
	"github.com/lima-vm/lima/v2/pkg/store"
)

func newSuspendCommand() *cobra.Command {
	suspendCmd := &cobra.Command{
		Use:               "suspend INSTANCE [INSTANCE, ...]",
		Short:             "Suspend an instance",
		Args:              WrapArgsError(cobra.ArbitraryArgs),
		RunE:              suspendAction,
		ValidArgsFunction: suspendBashComplete,
		GroupID:           basicCommand,
	}
	return suspendCmd
}

func suspendAction(cmd *cobra.Command, args []string) error {
	ctx := cmd.Context()

	instNames := args
	if len(instNames) == 0 {
		instNames = []string{DefaultInstanceName}
	}

	var errs []error
	for _, instName := range instNames {
		inst, err := store.Inspect(ctx, instName)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if err := instance.Suspend(ctx, inst); err != nil {
			errs = append(errs, err)
		}
	}

	if err := reconcile.Reconcile(ctx, ""); err != nil {
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}

func suspendBashComplete(cmd *cobra.Command, _ []string, _ string) ([]string, cobra.ShellCompDirective) {
	return bashCompleteInstanceNames(cmd)
}
