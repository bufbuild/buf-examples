// Copyright 2020-2026 Buf Technologies, Inc.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"buf.build/gen/go/bufbuild/registry/connectrpc/go/v2/buf/registry/webhook/v1/webhookv1connect"
	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPingIsAcknowledged(t *testing.T) {
	t.Parallel()
	requireAcknowledged(t, `{"id": "1", "type": "EVENT_TYPE_PING", "ping": {"webhookId": "2"}}`)
}

func TestModuleCommitsPushedIsAcknowledged(t *testing.T) {
	t.Parallel()
	requireAcknowledged(t, `{"id": "1", "type": "EVENT_TYPE_MODULE_COMMITS_PUSHED", "moduleCommitsPushed": {
		"pushedCommits": [{"module": {"name": "petapis"}, "commit": {"id": "3"}, "labelNames": ["main"]}]
	}}`)
}

func TestUnhandledEventTypeIsAcknowledged(t *testing.T) {
	t.Parallel()
	requireAcknowledged(t, `{"id": "1", "type": "EVENT_TYPE_MODULES_CREATED", "modulesCreated": {
		"modules": [{"name": "petapis"}]
	}}`)
}

// A newer BSR can send event types and fields that this receiver's generated
// code doesn't know.
func TestUnknownEventTypeIsAcknowledged(t *testing.T) {
	t.Parallel()
	requireAcknowledged(t, `{"id": "1", "type": "EVENT_TYPE_FROM_THE_FUTURE", "fromTheFuture": {}}`)
}

// requireAcknowledged delivers the event as the BSR does, as JSON over the
// Connect protocol, and requires the response that acknowledges it.
func requireAcknowledged(t *testing.T, eventJSON string) {
	t.Helper()
	mux := http.NewServeMux()
	connectServer := connect.NewServer()
	webhookv1connect.RegisterEventServiceHandler(connectServer, &webhookEventHandler{})
	connecthttp.Mount(mux, connectServer)
	request := httptest.NewRequestWithContext(
		context.Background(),
		http.MethodPost,
		webhookv1connect.EventServiceHandleEventProcedure,
		strings.NewReader(`{"event": `+eventJSON+`, "sendTime": "2026-01-01T00:00:00Z"}`),
	)
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	require.Equal(t, http.StatusOK, response.Code, response.Body.String())
	assert.JSONEq(t, "{}", response.Body.String())
}
