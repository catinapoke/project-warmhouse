package service

import (
	"context"
	"errors"
	"strings"

	"auth-service/proto"
)

type Implementation struct {
	proto.UnimplementedAuthServer
}

func NewAuthService() proto.AuthServer {
	return &Implementation{}
}

func (i *Implementation) Login(ctx context.Context, req *proto.LoginRequest) (*proto.LoginResponse, error) {
	if req == nil {
		return nil, errors.New("request is required")
	}

	email := strings.TrimSpace(req.GetEmail())
	password := strings.TrimSpace(req.GetPassword())
	if email == "" || password == "" {
		return nil, errors.New("email and password are required")
	}

	userID := mockUserID(email)

	return &proto.LoginResponse{
		Token:  "mock-token-" + userID,
		UserId: userID,
	}, nil
}

func (i *Implementation) Register(ctx context.Context, req *proto.RegisterRequest) (*proto.RegisterResponse, error) {
	if req == nil {
		return nil, errors.New("request is required")
	}

	email := strings.TrimSpace(req.GetEmail())
	password := strings.TrimSpace(req.GetPassword())
	if email == "" || password == "" {
		return nil, errors.New("email and password are required")
	}

	userID := mockUserID(email)

	return &proto.RegisterResponse{
		Token:  "mock-token-" + userID,
		UserId: userID,
	}, nil
}

func (i *Implementation) BindUserToHouse(ctx context.Context, req *proto.BindUserToHouseRequest) (*proto.BindUserToHouseResponse, error) {
	if req == nil {
		return nil, errors.New("request is required")
	}

	if strings.TrimSpace(req.GetUserId()) == "" || strings.TrimSpace(req.GetHouseNumber()) == "" {
		return nil, errors.New("user ID and house number are required")
	}

	return &proto.BindUserToHouseResponse{}, nil
}

func (i *Implementation) AssignUserRole(ctx context.Context, req *proto.AssignUserRoleRequest) (*proto.AssignUserRoleResponse, error) {
	if req == nil {
		return nil, errors.New("request is required")
	}

	if strings.TrimSpace(req.GetHouseId()) == "" || strings.TrimSpace(req.GetUserId()) == "" {
		return nil, errors.New("house ID and user ID are required")
	}

	if req.GetRole() == proto.HouseRole_HOUSE_ROLE_UNSPECIFIED {
		return nil, errors.New("role is required")
	}

	return &proto.AssignUserRoleResponse{}, nil
}

func (i *Implementation) RegisterHubToHouse(ctx context.Context, req *proto.RegisterHubToHouseRequest) (*proto.RegisterHubToHouseResponse, error) {
	if req == nil {
		return nil, errors.New("request is required")
	}

	if strings.TrimSpace(req.GetHouseId()) == "" || strings.TrimSpace(req.GetHubId()) == "" {
		return nil, errors.New("house ID and hub ID are required")
	}

	return &proto.RegisterHubToHouseResponse{}, nil
}

func (i *Implementation) GetHubPublicKey(ctx context.Context, req *proto.GetHubPublicKeyRequest) (*proto.GetHubPublicKeyResponse, error) {
	if req == nil {
		return nil, errors.New("request is required")
	}

	hubID := strings.TrimSpace(req.GetHubId())
	token := strings.TrimSpace(req.GetToken())
	if hubID == "" || token == "" {
		return nil, errors.New("hub ID and token are required")
	}

	return &proto.GetHubPublicKeyResponse{
		PublicKey: "mock-public-key-" + hubID,
	}, nil
}

func mockUserID(email string) string {
	normalized := strings.NewReplacer("@", "-", ".", "-", "+", "-").Replace(strings.ToLower(strings.TrimSpace(email)))
	if normalized == "" {
		return "user"
	}

	return "user-" + normalized
}
