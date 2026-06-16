package service

import (
	"context"
	"errors"

	"github.com/valenrio66/try-grpc/internal/auth"
	commonErr "github.com/valenrio66/try-grpc/internal/common/errors"
	"github.com/valenrio66/try-grpc/internal/model"
	"github.com/valenrio66/try-grpc/internal/repository"
	"github.com/valenrio66/try-grpc/pb"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type UserService struct {
	pb.UnimplementedUserServiceServer
	repo       repository.UserRepository
	log        *zap.Logger
	jwtManager *auth.JWTManager
}

func NewUserService(repo repository.UserRepository, log *zap.Logger, jwtManager *auth.JWTManager) *UserService {
	return &UserService{
		repo:       repo,
		log:        log,
		jwtManager: jwtManager,
	}
}

func (s *UserService) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.GetUserResponse, error) {
	s.log.Info("Received GetUser request", zap.String("id", req.GetId()))

	if err := req.Validate(); err != nil {
		s.log.Warn("Validation failed", zap.Error(err))
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	user, err := s.repo.GetByID(ctx, req.GetId())
	if err != nil {
		if errors.Is(err, commonErr.ErrNotFound) {
			return nil, status.Error(codes.NotFound, "User not found")
		}

		s.log.Error("Failed to fetch user from database", zap.Error(err))
		return nil, status.Error(codes.Internal, "Internal server error")
	}

	return &pb.GetUserResponse{
		Id:    user.ID,
		Name:  user.Name,
		Email: user.Email,
	}, nil
}

func (s *UserService) CreateUser(ctx context.Context, req *pb.CreateUserRequest) (*pb.CreateUserResponse, error) {
	s.log.Info("Received CreateUser request", zap.String("email", req.GetEmail()))

	if err := req.Validate(); err != nil {
		s.log.Warn("Validation failed", zap.Error(err))
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.GetPassword()), bcrypt.DefaultCost)
	if err != nil {
		s.log.Error("Failed to hash password", zap.Error(err))
		return nil, status.Error(codes.Internal, "Failed to process secure data")
	}

	user := &model.User{
		Name:     req.GetName(),
		Email:    req.GetEmail(),
		Password: string(hashedPassword),
	}

	if err := s.repo.Create(ctx, user); err != nil {
		if errors.Is(err, commonErr.ErrDuplicateEmail) {
			s.log.Warn("Registration failed, email duplicate", zap.String("email", req.GetEmail()))
			return nil, status.Error(codes.AlreadyExists, "Email already registered")
		}

		s.log.Error("Failed to create user in database", zap.Error(err))
		return nil, status.Error(codes.Internal, "Failed to register user")
	}

	return &pb.CreateUserResponse{
		Id:    user.ID,
		Name:  user.Name,
		Email: user.Email,
		Role:  user.Role,
	}, nil
}

func (s *UserService) LoginUser(ctx context.Context, req *pb.LoginUserRequest) (*pb.LoginUserResponse, error) {
	s.log.Info("Received LoginUser request", zap.String("email", req.GetEmail()))

	if err := req.Validate(); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	user, err := s.repo.GetByEmail(ctx, req.GetEmail())
	if err != nil {
		if errors.Is(err, commonErr.ErrNotFound) {
			return nil, status.Error(codes.Unauthenticated, "Invalid email or password")
		}
		s.log.Error("Database error during login", zap.Error(err))
		return nil, status.Error(codes.Internal, "Internal server error")
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.GetPassword()))
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "Invalid email or password")
	}

	tokenString, err := s.jwtManager.GenerateToken(user.ID, user.Role)
	if err != nil {
		s.log.Error("Failed to sign JWT token", zap.Error(err))
		return nil, status.Error(codes.Internal, "Failed to generate token")
	}

	return &pb.LoginUserResponse{
		Id:    user.ID,
		Token: tokenString,
	}, nil
}
