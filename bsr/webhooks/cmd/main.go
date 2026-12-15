package main

import (
	"context"
	"fmt"
	"net/http"

	"buf.build/gen/go/bufbuild/registry/connectrpc/go/v2/buf/registry/webhook/v1/webhookv1connect"
	webhookv1 "buf.build/gen/go/bufbuild/registry/protocolbuffers/go/buf/registry/webhook/v1"
	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
)

type webhookEventHandler struct{}

func (h *webhookEventHandler) HandleEvent(
	_ context.Context,
	request *webhookv1.HandleEventRequest,
) (*webhookv1.HandleEventResponse, error) {
	event := request.GetEvent()
	switch event.GetType() {
	case webhookv1.EventType_EVENT_TYPE_PING:
		fmt.Println("received ping event:", event.GetPing())
	case webhookv1.EventType_EVENT_TYPE_MODULE_COMMITS_PUSHED:
		fmt.Println("received module commits pushed event:", event.GetModuleCommitsPushed())
	default:
		// Acknowledge event types this receiver doesn't handle, so the BSR
		// doesn't retry them.
		fmt.Println("unhandled event:", event.GetType())
	}
	// Returning without an error acknowledges the event.
	return &webhookv1.HandleEventResponse{}, nil
}

func main() {
	mux := http.NewServeMux()
	connectServer := connect.NewServer()
	webhookv1connect.RegisterEventServiceHandler(connectServer, &webhookEventHandler{})
	connecthttp.Mount(mux, connectServer)
	http.ListenAndServe("localhost:8080", mux)
}
