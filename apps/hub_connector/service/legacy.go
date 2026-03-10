package service

import (
	"context"
	"errors"
	"hub-connector/proto"
	"math/rand/v2"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"
)

func (i *Implementation) GetLocationTemperature(ctx context.Context, req *proto.GetLocationTemperatureRequest) (*proto.GetLocationTemperatureResponse, error) {
	location := req.LocationId
	if location == "" {
		return nil, errors.New("location is required")
	}

	var sensorID string
	switch location {
	case "Living Room":
		sensorID = "1"
	case "Bedroom":
		sensorID = "2"
	case "Kitchen":
		sensorID = "3"
	default:
		sensorID = "0"
	}

	return &proto.GetLocationTemperatureResponse{
		Data: &proto.TemperatureData{
			Temperature: rand.Float64() * 100,
			Unit:        "C",
			Timestamp:   &timestamppb.Timestamp{Seconds: time.Now().Unix()},
			Location:    location,
			SensorId:    sensorID,
			SensorType:  "temperature",
			Description: "Temperature data",
		},
	}, nil
}

func (i *Implementation) GetLocationTemperatureBySensorID(ctx context.Context, req *proto.GetLocationTemperatureBySensorIDRequest) (*proto.GetLocationTemperatureBySensorIDResponse, error) {
	sensorID := req.SensorId
	if sensorID == "" {
		return nil, errors.New("sensor ID is required")
	}
	var location string
	switch sensorID {
	case "1":
		location = "Living Room"
	case "2":
		location = "Bedroom"
	case "3":
		location = "Kitchen"
	default:
		location = "Unknown"
	}

	return &proto.GetLocationTemperatureBySensorIDResponse{
		Data: &proto.TemperatureData{
			Temperature: rand.Float64() * 100,
			Unit:        "C",
			Timestamp:   &timestamppb.Timestamp{Seconds: time.Now().Unix()},
			Location:    location,
			SensorId:    sensorID,
			SensorType:  "temperature",
			Description: "Temperature data",
		},
	}, nil
}
