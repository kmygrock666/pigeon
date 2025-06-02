package grpc_service

import (
	"context"
	"fmt"

	"pigeon/external/grpc/federer"
	usain "pigeon/external/grpc/usian"
	"pigeon/internal/di"
)

var extenderService *ExtenderService

type ExtenderService struct {
	UsainClient   usain.UsainServiceClient
	FedererClient federer.FedererServiceClient
}

func NewExtenderService() *ExtenderService {
	if extenderService == nil {
		container := di.GetGlobalContainer()
		extenderService = &ExtenderService{
			FedererClient: federer.NewFedererServiceClient(container.GetGrpc("federer")),
			UsainClient:   usain.NewUsainServiceClient(container.GetGrpc("usain")),
		}
	}
	return extenderService
}

// 範例：呼叫 federer 的 GetInfoData
func (s *ExtenderService) GetFedererInfo(ctx context.Context) (interface{}, error) {
	resp, err := s.FedererClient.GetInfoData(ctx, &federer.EmptyRequest{})
	if err != nil {
		return nil, fmt.Errorf("failed to call federer GetInfoData: %w", err)
	}
	return resp, nil
}
