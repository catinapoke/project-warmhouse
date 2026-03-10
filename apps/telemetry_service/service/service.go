package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"telemetry-service/proto"

	"google.golang.org/protobuf/types/known/timestamppb"
)

type Implementation struct {
	proto.UnimplementedTelemetryServer
	mu      sync.RWMutex
	history map[string][]*proto.TelemetryPoint
}

func NewTelemetryService() proto.TelemetryServer {
	return &Implementation{
		history: make(map[string][]*proto.TelemetryPoint),
	}
}

func (i *Implementation) WriteTelemetry(ctx context.Context, req *proto.WriteTelemetryRequest) (*proto.WriteTelemetryResponse, error) {
	if req == nil {
		return nil, errors.New("request is required")
	}

	deviceID := strings.TrimSpace(req.GetDeviceId())
	if deviceID == "" {
		return nil, errors.New("device ID is required")
	}

	point := &proto.TelemetryPoint{
		DeviceId:  deviceID,
		Timestamp: req.GetTimestamp(),
		Metrics:   cloneMetrics(req.GetMetrics()),
	}
	if point.Timestamp == nil {
		point.Timestamp = timestamppb.Now()
	}

	i.mu.Lock()
	i.history[deviceID] = append(i.history[deviceID], point)
	i.mu.Unlock()

	return &proto.WriteTelemetryResponse{}, nil
}

func (i *Implementation) GetDeviceTelemetryHistory(ctx context.Context, req *proto.GetDeviceTelemetryHistoryRequest) (*proto.GetDeviceTelemetryHistoryResponse, error) {
	if req == nil {
		return nil, errors.New("request is required")
	}

	deviceID := strings.TrimSpace(req.GetDeviceId())
	if deviceID == "" {
		return nil, errors.New("device ID is required")
	}

	points := i.pointsForDevice(deviceID)
	filtered := make([]*proto.TelemetryPoint, 0, len(points))
	for _, point := range points {
		if !matchesRange(point.GetTimestamp(), req.GetFrom(), req.GetTo()) {
			continue
		}

		filtered = append(filtered, clonePoint(point))
	}

	return &proto.GetDeviceTelemetryHistoryResponse{
		Telemetry: filtered,
	}, nil
}

func (i *Implementation) BuildHouseReport(ctx context.Context, req *proto.BuildHouseReportRequest) (*proto.BuildHouseReportResponse, error) {
	if req == nil {
		return nil, errors.New("request is required")
	}

	houseID := strings.TrimSpace(req.GetHouseId())
	reportType := strings.TrimSpace(req.GetReportType())
	if houseID == "" || reportType == "" {
		return nil, errors.New("house ID and report type are required")
	}

	reportID := fmt.Sprintf("report-%s-%s", houseID, normalize(reportType))

	return &proto.BuildHouseReportResponse{
		ReportId:  reportID,
		ReportUrl: "https://mock.telemetry.local/reports/" + reportID,
	}, nil
}

func (i *Implementation) pointsForDevice(deviceID string) []*proto.TelemetryPoint {
	i.mu.RLock()
	stored := append([]*proto.TelemetryPoint(nil), i.history[deviceID]...)
	i.mu.RUnlock()

	if len(stored) > 0 {
		return stored
	}

	now := time.Now().UTC()

	return []*proto.TelemetryPoint{
		{
			DeviceId:  deviceID,
			Timestamp: timestamppb.New(now.Add(-10 * time.Minute)),
			Metrics: []*proto.MetricValue{
				{Key: "temperature", NumericValue: 21.6, Unit: "C"},
			},
		},
		{
			DeviceId:  deviceID,
			Timestamp: timestamppb.New(now),
			Metrics: []*proto.MetricValue{
				{Key: "temperature", NumericValue: 22.1, Unit: "C"},
			},
		},
	}
}

func matchesRange(ts, from, to *timestamppb.Timestamp) bool {
	if ts == nil {
		return true
	}

	pointTime := ts.AsTime()
	if from != nil && pointTime.Before(from.AsTime()) {
		return false
	}

	if to != nil && pointTime.After(to.AsTime()) {
		return false
	}

	return true
}

func clonePoint(point *proto.TelemetryPoint) *proto.TelemetryPoint {
	if point == nil {
		return nil
	}

	return &proto.TelemetryPoint{
		DeviceId:  point.GetDeviceId(),
		Timestamp: point.GetTimestamp(),
		Metrics:   cloneMetrics(point.GetMetrics()),
	}
}

func cloneMetrics(metrics []*proto.MetricValue) []*proto.MetricValue {
	cloned := make([]*proto.MetricValue, 0, len(metrics))
	for _, metric := range metrics {
		cloned = append(cloned, &proto.MetricValue{
			Key:          metric.GetKey(),
			NumericValue: metric.GetNumericValue(),
			TextValue:    metric.GetTextValue(),
			Unit:         metric.GetUnit(),
		})
	}

	return cloned
}

func normalize(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}
