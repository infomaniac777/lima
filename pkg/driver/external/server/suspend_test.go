// SPDX-FileCopyrightText: Copyright The Lima Authors
// SPDX-License-Identifier: Apache-2.0

package server

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"testing"

	"github.com/sirupsen/logrus"
	"google.golang.org/grpc"
	"gotest.tools/v3/assert"

	"github.com/lima-vm/lima/v2/pkg/driver"
	pb "github.com/lima-vm/lima/v2/pkg/driver/external"
	"github.com/lima-vm/lima/v2/pkg/driver/external/client"
)

type baseMockDriver struct {
	driver.Driver
}

type suspendMockDriver struct {
	driver.Driver
	suspended bool
}

func (m *suspendMockDriver) Suspend(_ context.Context) error {
	m.suspended = true
	return nil
}

func startTestDriverClient(t *testing.T, drv driver.Driver) *client.DriverClient {
	t.Helper()
	dir, err := os.MkdirTemp("/tmp", "lima-ext-")
	assert.NilError(t, err)
	t.Cleanup(func() { _ = os.RemoveAll(dir) })

	sockPath := filepath.Join(dir, "d.sock")
	var lc net.ListenConfig
	lis, err := lc.Listen(t.Context(), "unix", sockPath)
	assert.NilError(t, err)
	t.Cleanup(func() { _ = lis.Close() })

	srv := grpc.NewServer()
	pb.RegisterDriverServer(srv, &DriverServer{driver: drv, logger: logrus.New()})
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)

	c, err := client.NewDriverClient(sockPath, logrus.New())
	assert.NilError(t, err)
	t.Cleanup(func() { _ = c.Conn.Close() })
	return c
}

func TestExternalDriverSuspend(t *testing.T) {
	t.Run("supported", func(t *testing.T) {
		drv := &suspendMockDriver{}
		c := startTestDriverClient(t, drv)
		assert.NilError(t, c.Suspend(t.Context()))
		assert.Assert(t, drv.suspended)
	})

	t.Run("unsupported", func(t *testing.T) {
		drv := &baseMockDriver{}
		c := startTestDriverClient(t, drv)
		err := c.Suspend(t.Context())
		assert.ErrorIs(t, err, driver.ErrDriverNotSuspender)
	})
}
