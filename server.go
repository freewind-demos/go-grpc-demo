package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"sync"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"

	pb "github.com/freewind-demos/go-grpc-demo/proto"
)

// UserServer 实现 UserServiceServer 接口
type UserServer struct {
	pb.UnimplementedUserServiceServer
	users  map[int64]*pb.User
	nextID int64
	mu     sync.Mutex
}

func NewUserServer() *UserServer {
	return &UserServer{
		users:  make(map[int64]*pb.User),
		nextID: 1,
	}
}

// GetUser 获取用户信息
func (s *UserServer) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	user, ok := s.users[req.Id]
	if !ok {
		return nil, fmt.Errorf("用户 ID %d 不存在", req.Id)
	}
	return user, nil
}

// CreateUser 创建用户
func (s *UserServer) CreateUser(ctx context.Context, req *pb.CreateUserRequest) (*pb.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	user := &pb.User{
		Id:        s.nextID,
		Name:      req.Name,
		Email:     req.Email,
		Age:       req.Age,
		CreatedAt: time.Now().Format(time.RFC3339),
	}
	s.users[s.nextID] = user
	s.nextID++

	log.Printf("创建用户: %s (ID: %d)", user.Name, user.Id)
	return user, nil
}

// ListUsers 列出所有用户
func (s *UserServer) ListUsers(ctx context.Context, req *pb.ListUsersRequest) (*pb.ListUsersResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	var users []*pb.User
	for _, user := range s.users {
		users = append(users, user)
	}

	// 分页处理
	start := int(req.Page-1) * req.PageSize
	end := start + int(req.PageSize)
	if start > len(users) {
		users = []*pb.User{}
	} else {
		if end > len(users) {
			end = len(users)
		}
		users = users[start:end]
	}

	return &pb.ListUsersResponse{
		Users: users,
		Total: int32(len(s.users)),
	}, nil
}

// Chat 双向流式聊天
func (s *UserServer) Chat(stream pb.UserService_ChatServer) error {
	for {
		req, err := stream.Recv()
		if err != nil {
			log.Printf("流结束: %v", err)
			return nil
		}

		response := &pb.ChatResponse{
			Message:   fmt.Sprintf("服务端收到: %s", req.Message),
			Timestamp: time.Now().Format(time.RFC3339),
		}

		if err := stream.Send(response); err != nil {
			return err
		}
		log.Printf("处理消息: %s", req.Message)
	}
}

func main() {
	// 创建 gRPC 服务器
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("监听失败: %v", err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterUserServiceServer(grpcServer, NewUserServer())

	log.Println("gRPC 服务启动在 :50051")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}

// 为兼容旧版 protobuf 编译器添加此方法
func (s *UserServer) mustEmbedUnimplementedUserServiceServer() {}
