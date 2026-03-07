package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"device-hub/proto"
)

type Implementation struct {
	proto.UnimplementedDeviceHubServer
	authHost string
}

func NewDeviceHubService(authHost string) proto.DeviceHubServer {
	return &Implementation{authHost: strings.TrimSpace(authHost)}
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

	if i.authHost == "" {
		return nil, errors.New("AUTH_HOST is required to register hub")
	}

	hubID := "hub-" + houseID

	if err := i.registerHubToHouse(ctx, houseID, hubID); err != nil {
		return nil, fmt.Errorf("register hub to house: %w", err)
	}

	return &proto.InitializeHubResponse{
		HouseId:   houseID,
		HubId:     hubID,
		PublicKey: "mock-public-key-" + hubID,
	}, nil
}

// registerHubToHouse calls auth_service RegisterHubToHouse HTTP endpoint.
func (i *Implementation) registerHubToHouse(ctx context.Context, houseID, hubID string) error {
	base := strings.TrimSpace(i.authHost)
	if base == "" {
		return errors.New("AUTH_HOST is empty")
	}
	if !strings.HasPrefix(base, "http://") && !strings.HasPrefix(base, "https://") {
		base = "http://" + base
	}
	url := base + "/v1/houses:registerHub"

	body := map[string]string{"house_id": houseID, "hub_id": hubID}
	jsonBody, err := json.Marshal(body)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, strings.NewReader(string(jsonBody)))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("auth service returned status %d", resp.StatusCode)
	}
	return nil
}
