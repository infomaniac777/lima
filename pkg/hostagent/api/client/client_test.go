// SPDX-FileCopyrightText: Copyright The Lima Authors
// SPDX-License-Identifier: Apache-2.0

package client

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"gotest.tools/v3/assert"
)

func TestClientSuspend(t *testing.T) {
	t.Run("accepted", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, r.Method, http.MethodPost)
			assert.Equal(t, r.URL.Path, "/v1/suspend")
			w.WriteHeader(http.StatusAccepted)
		}))
		defer srv.Close()

		c := &client{Client: srv.Client(), version: "v1", dummyHost: srv.Listener.Addr().String()}
		assert.NilError(t, c.Suspend(t.Context()))
	})

	t.Run("not implemented", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotImplemented)
			_, _ = w.Write([]byte(`{"message":"driver \"qemu\": driver does not support suspend"}`))
		}))
		defer srv.Close()

		c := &client{Client: srv.Client(), version: "v1", dummyHost: srv.Listener.Addr().String()}
		assert.ErrorContains(t, c.Suspend(t.Context()), "does not support suspend")
	})

	t.Run("not found", func(t *testing.T) {
		srv := httptest.NewServer(http.NotFoundHandler())
		defer srv.Close()

		c := &client{Client: srv.Client(), version: "v1", dummyHost: srv.Listener.Addr().String()}
		assert.ErrorContains(t, c.Suspend(t.Context()), "hostagent does not support suspend")
	})
}
