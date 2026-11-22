// Copyright 2026 AGNTCY Contributors (https://github.com/agntcy)
// SPDX-License-Identifier: Apache-2.0

package grpc

import (
	"context"
	"encoding/json"
	"io"

	"github.com/agntcy/identity-service/internal/core/policy"
	extprocv3 "github.com/envoyproxy/go-control-plane/envoy/service/ext_proc/v3"
)

type EnvoyStreamTapServer struct {
	extprocv3.UnimplementedExternalProcessorServer
	Monitor *policy.AuthoritativeMonitor
}

func (s *EnvoyStreamTapServer) Process(stream extprocv3.ExternalProcessor_ProcessServer) error {
	var agentDID string

	for {
		req, err := stream.Recv()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}

		switch v := req.Request.(type) {
		case *extprocv3.ProcessingRequest_RequestHeaders:
			for _, h := range v.RequestHeaders.Headers.Headers {
				if h.Key == "x-agntcy-agent-did" {
					agentDID = string(h.RawValue)
				}
			}
			_ = stream.Send(&extprocv3.ProcessingResponse{
				Response: &extprocv3.ProcessingResponse_RequestHeaders{},
			})

		case *extprocv3.ProcessingRequest_ResponseBody:
			bodyCopy := append([]byte(nil), v.ResponseBody.Body...)
			go s.inspectChunkAsync(context.Background(), agentDID, bodyCopy)

			_ = stream.Send(&extprocv3.ProcessingResponse{
				Response: &extprocv3.ProcessingResponse_ResponseBody{},
			})
		}
	}
}

func (s *EnvoyStreamTapServer) inspectChunkAsync(ctx context.Context, agentDID string, rawSSE []byte) {
	var payload map[string]any
	if err := json.Unmarshal(rawSSE, &payload); err != nil {
		return
	}
}
