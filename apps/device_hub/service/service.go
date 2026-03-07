package service

import (
	"context"
	"errors"
	"strings"

	"device-hub/proto"
)

type Implementation struct {
	proto.UnimplementedDeviceHubServer
}

func NewDeviceHubService() proto.DeviceHubServer {
	return &Implementation{}
}

func (i *Implementation) InitializeHub(ctx context.Context, req *proto.InitializeHubRequest) (*proto.InitializeHubResponse, error) {
	if req == nil {
		return nil, errors.New("request is required")
	}

	userToken := strings.TrimSpace(req.GetUserToken())
	houseID := strings.TrimSpace(req.GetHouseId())
	if userToken == "" || houseID == "" {
		return nil, errors.New("user token and house ID are required")
	}

	hubID := "hub-" + houseID

	return &proto.InitializeHubResponse{
		HouseId:   houseID,
		HubId:     hubID,
		PublicKey: "mock-public-key-" + hubID,
	}, nil
}
