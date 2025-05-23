package grpc_service

import (
	"context"
	"fmt"

	"pigeon/external/grpc/federer"
	"pigeon/internal/di"
)

type ExtenderService struct {
	federerClient federer.FedererServiceClient
}

func NewExtenderService() *ExtenderService {
	container := di.GetGlobalContainer()
	return &ExtenderService{
		federerClient: federer.NewFedererServiceClient(container.GetGrpc("federer")),
	}
}

// 範例：呼叫 federer 的 GetInfoData
func (s *ExtenderService) GetFedererInfo(ctx context.Context) (interface{}, error) {
	resp, err := s.federerClient.GetInfoData(ctx, &federer.EmptyRequest{})
	if err != nil {
		return nil, fmt.Errorf("failed to call federer GetInfoData: %w", err)
	}
	return resp, nil
}
