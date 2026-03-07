package service

import (
	"context"
	"errors"
	"hub-connector/proto"
	"io"
	"strings"
)

const mockHouseID = "house-1"

type Implementation struct {
	proto.UnimplementedHubConnectorServer
}

func NewHubConnectorService() proto.HubConnectorServer {
	return &Implementation{}
}

func (i *Implementation) GetDeviceStates(ctx context.Context, req *proto.GetDeviceStatesRequest) (*proto.GetDeviceStatesResponse, error) {
	if req == nil {
		return nil, errors.New("request is required")
	}

	if strings.TrimSpace(req.HouseId) == "" {
		return nil, errors.New("house ID is required")
	}

	if req.HouseId != mockHouseID {
		return &proto.GetDeviceStatesResponse{
			Devices: []*proto.DeviceState{},
		}, nil
	}

	devices := filterDevices(mockDevices(), req)

	return &proto.GetDeviceStatesResponse{
		Devices: devices,
	}, nil
}

func (i *Implementation) SetDeviceState(ctx context.Context, req *proto.SetDeviceStateRequest) (*proto.SetDeviceStateResponse, error) {
	if req == nil {
		return nil, errors.New("request is required")
	}

	deviceID := strings.TrimSpace(req.DeviceId)
	if deviceID == "" {
		return nil, errors.New("device ID is required")
	}

	targetState := normalize(req.TargetState)
	if targetState == "" {
		return nil, errors.New("target state is required")
	}

	device, ok := deviceByID(deviceID)
	if !ok {
		return nil, errors.New("device not found")
	}

	if !isAllowedState(device.DeviceType, targetState) {
		return nil, errors.New("invalid target state for device type")
	}

	return &proto.SetDeviceStateResponse{}, nil
}

func (i *Implementation) ConnectHub(stream proto.HubConnector_ConnectHubServer) error {
	firstMessage, err := stream.Recv()
	if err != nil {
		if errors.Is(err, io.EOF) {
			return nil
		}

		return err
	}

	if strings.TrimSpace(firstMessage.GetHubId()) == "" {
		return errors.New("hub ID is required")
	}

	if firstMessage.GetHello() == nil {
		return errors.New("hello payload is required in the first message")
	}

	if err := stream.Send(&proto.ConnectHubResponse{
		Payload: &proto.ConnectHubResponse_Accepted{
			Accepted: &proto.ConnectHubAccepted{
				SessionId: "session-" + firstMessage.GetHubId(),
			},
		},
	}); err != nil {
		return err
	}

	for {
		req, recvErr := stream.Recv()
		if recvErr != nil {
			if errors.Is(recvErr, io.EOF) {
				return nil
			}

			return recvErr
		}

		if strings.TrimSpace(req.GetHubId()) == "" {
			return errors.New("hub ID is required")
		}

		ack, ackErr := buildAck(req)
		if ackErr != nil {
			return ackErr
		}

		if err := stream.Send(ack); err != nil {
			return err
		}
	}
}

func mockDevices() []*proto.DeviceState {
	return []*proto.DeviceState{
		{
			DeviceId:   "temp-1",
			DeviceType: "temperature",
			Room:       "Living Room",
			Online:     true,
			State:      "active",
			Attributes: []*proto.KeyValue{
				{Key: "unit", Value: "C"},
				{Key: "current_temperature", Value: "22.4"},
			},
		},
		{
			DeviceId:   "light-1",
			DeviceType: "light",
			Room:       "Bedroom",
			Online:     true,
			State:      "off",
			Attributes: []*proto.KeyValue{
				{Key: "brightness", Value: "0"},
			},
		},
		{
			DeviceId:   "lock-1",
			DeviceType: "door_lock",
			Room:       "Kitchen",
			Online:     true,
			State:      "locked",
			Attributes: []*proto.KeyValue{
				{Key: "battery", Value: "78"},
			},
		},
		{
			DeviceId:   "light-2",
			DeviceType: "light",
			Room:       "Kitchen",
			Online:     false,
			State:      "off",
			Attributes: []*proto.KeyValue{
				{Key: "brightness", Value: "0"},
			},
		},
	}
}

func filterDevices(devices []*proto.DeviceState, req *proto.GetDeviceStatesRequest) []*proto.DeviceState {
	filtered := make([]*proto.DeviceState, 0, len(devices))
	room := normalize(req.GetRoom())
	deviceType := normalize(req.GetDeviceType())

	for _, device := range devices {
		if room != "" && normalize(device.Room) != room {
			continue
		}

		if deviceType != "" && normalize(device.DeviceType) != deviceType {
			continue
		}

		if req.GetOnlyOnline() && !device.Online {
			continue
		}

		filtered = append(filtered, cloneDevice(device))
	}

	return filtered
}

func deviceByID(deviceID string) (*proto.DeviceState, bool) {
	for _, device := range mockDevices() {
		if device.DeviceId == deviceID {
			return cloneDevice(device), true
		}
	}

	return nil, false
}

func isAllowedState(deviceType, targetState string) bool {
	allowedStates := map[string]map[string]struct{}{
		"light": {
			"on":  {},
			"off": {},
		},
		"door_lock": {
			"locked":   {},
			"unlocked": {},
		},
		"temperature": {
			"active":   {},
			"inactive": {},
		},
	}

	deviceStates, ok := allowedStates[normalize(deviceType)]
	if !ok {
		return false
	}

	_, ok = deviceStates[targetState]

	return ok
}

func buildAck(req *proto.ConnectHubRequest) (*proto.ConnectHubResponse, error) {
	var correlationID string
	var message string

	switch payload := req.Payload.(type) {
	case *proto.ConnectHubRequest_Hello:
		correlationID = "hello"
		message = "hello received"
	case *proto.ConnectHubRequest_DeviceChanges:
		correlationID = "device-changes"
		message = "device changes received"
	case *proto.ConnectHubRequest_ControlResult:
		correlationID = payload.ControlResult.GetCommandId()
		if correlationID == "" {
			correlationID = "control-result"
		}
		message = "control result received"
	case *proto.ConnectHubRequest_SyncDevicesResult:
		correlationID = payload.SyncDevicesResult.GetRequestId()
		if correlationID == "" {
			correlationID = "sync-devices"
		}
		message = "device sync received"
	case *proto.ConnectHubRequest_Telemetry:
		correlationID = "telemetry"
		message = "telemetry received"
	default:
		return nil, errors.New("unsupported connect hub payload")
	}

	return &proto.ConnectHubResponse{
		Payload: &proto.ConnectHubResponse_Ack{
			Ack: &proto.StreamAck{
				CorrelationId: correlationID,
				Message:       message,
			},
		},
	}, nil
}

func cloneDevice(device *proto.DeviceState) *proto.DeviceState {
	if device == nil {
		return nil
	}

	attributes := make([]*proto.KeyValue, 0, len(device.Attributes))
	for _, attribute := range device.Attributes {
		attributes = append(attributes, &proto.KeyValue{
			Key:   attribute.Key,
			Value: attribute.Value,
		})
	}

	return &proto.DeviceState{
		DeviceId:   device.DeviceId,
		DeviceType: device.DeviceType,
		Room:       device.Room,
		Online:     device.Online,
		State:      device.State,
		Attributes: attributes,
	}
}

func normalize(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}
