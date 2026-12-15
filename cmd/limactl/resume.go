// SPDX-FileCopyrightText: Copyright The Lima Authors
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/lima-vm/lima/v2/pkg/instance"
	"github.com/lima-vm/lima/v2/pkg/limatype"
	"github.com/lima-vm/lima/v2/pkg/networks/reconcile"
	"github.com/lima-vm/lima/v2/pkg/store"
)

func newResumeCommand() *cobra.Command {
	resumeCmd := &cobra.Command{
		Use:               "resume INSTANCE [INSTANCE, ...]",
		Short:             "Resume a suspended instance",
		Args:              WrapArgsError(cobra.ArbitraryArgs),
		RunE:              resumeAction,
		ValidArgsFunction: resumeBashComplete,
		GroupID:           basicCommand,
	}
	resumeCmd.Flags().Bool("foreground", false, "Run the hostagent in the foreground")
	return resumeCmd
}

func resumeAction(cmd *cobra.Command, args []string) error {
	ctx := cmd.Context()

	instNames := args
	if len(instNames) == 0 {
		instNames = []string{DefaultInstanceName}
	}

	foreground, err := cmd.Flags().GetBool("foreground")
	if err != nil {
		return err
	}

	var errs []error
	for _, instName := range instNames {
		inst, err := store.Inspect(ctx, instName)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if inst.Status != limatype.StatusSuspended {
			errs = append(errs, fmt.Errorf("instance %#q is not suspended (status %#q)", inst.Name, inst.Status))
			continue
		}
		if err := reconcile.Reconcile(ctx, inst.Name); err != nil {
			errs = append(errs, err)
			continue
		}
		if err := instance.Start(ctx, inst, foreground, false); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func resumeBashComplete(cmd *cobra.Command, _ []string, _ string) ([]string, cobra.ShellCompDirective) {
	return bashCompleteInstanceNames(cmd)
}
