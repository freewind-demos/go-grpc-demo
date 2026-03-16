package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "github.com/freewind-demos/go-grpc-demo/proto"
)

func main() {
	// 连接 gRPC 服务器
	conn, err := grpc.Dial("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("连接失败: %v", err)
	}
	defer conn.Close()

	client := pb.NewUserServiceClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// 1. 创建用户
	fmt.Println("=== 创建用户 ===")
	user1, err := client.CreateUser(ctx, &pb.CreateUserRequest{
		Name:  "张三",
		Email: "zhangsan@example.com",
		Age:   25,
	})
	if err != nil {
		log.Fatalf("创建用户失败: %v", err)
	}
	fmt.Printf("创建用户成功: ID=%d, Name=%s, Email=%s\n", user1.Id, user1.Name, user1.Email)

	user2, err := client.CreateUser(ctx, &pb.CreateUserRequest{
		Name:  "李四",
		Email: "lisi@example.com",
		Age:   30,
	})
	if err != nil {
		log.Fatalf("创建用户失败: %v", err)
	}
	fmt.Printf("创建用户成功: ID=%d, Name=%s, Email=%s\n", user2.Id, user2.Name, user2.Email)

	// 2. 获取用户
	fmt.Println("\n=== 获取用户 ===")
	getUser, err := client.GetUser(ctx, &pb.GetUserRequest{Id: user1.Id})
	if err != nil {
		log.Fatalf("获取用户失败: %v", err)
	}
	fmt.Printf("用户信息: ID=%d, Name=%s, Email=%s, Age=%d\n",
		getUser.Id, getUser.Name, getUser.Email, getUser.Age)

	// 3. 列出用户
	fmt.Println("\n=== 列出用户 ===")
	listRes, err := client.ListUsers(ctx, &pb.ListUsersRequest{
		Page:     1,
		PageSize: 10,
	})
	if err != nil {
		log.Fatalf("列出用户失败: %v", err)
	}
	fmt.Printf("总用户数: %d\n", listRes.Total)
	for _, u := range listRes.Users {
		fmt.Printf("  - ID=%d, Name=%s, Age=%d\n", u.Id, u.Name, u.Age)
	}

	// 4. 双向流式聊天
	fmt.Println("\n=== 双向流式聊天 ===")
	chatCtx, chatCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer chatCancel()

	stream, err := client.Chat(chatCtx)
	if err != nil {
		log.Fatalf("打开流失败: %v", err)
	}

	// 发送消息
	messages := []string{"你好!", "今天天气不错", "再见!"}
	for _, msg := range messages {
		if err := stream.Send(&pb.ChatRequest{Message: msg}); err != nil {
			log.Fatalf("发送消息失败: %v", err)
		}
		fmt.Printf("客户端发送: %s\n", msg)

		resp, err := stream.Recv()
		if err != nil {
			log.Fatalf("接收消息失败: %v", err)
		}
		fmt.Printf("服务端响应: %s (时间: %s)\n", resp.Message, resp.Timestamp)
	}

	stream.CloseSend()
	fmt.Println("\ngRPC 客户端演示完成!")
}
