package main

import (
	"log"
	"net"

	"wallet/controller"
	handler "wallet/grpc/handler"
	pb "wallet/grpc/proto"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
)

func main() {
	go func() {
		lis, err := net.Listen("tcp", ":8081")
		if err != nil {
			log.Fatalf("failed to listen grpc: %v", err)
		}
		grpcServer := grpc.NewServer()
		pb.RegisterWalletServiceServer(grpcServer, &handler.WalletGRPCServer{})
		log.Println("gRPC server listening on :8081")
		if err = grpcServer.Serve(lis); err != nil {
			log.Fatalf("failed to serve grpc: %v", err)
		}
	}()
	r := gin.New()
	r.POST("/wallets", controller.WalletController.CreateWallet)
	r.GET("/wallets/:wallet_id", controller.WalletController.GetWallet)
	r.POST("/wallets/:wallet_id/add_chips", controller.WalletController.AddChips)
	r.POST("/wallets/transfer", controller.WalletController.Transfer)
	r.Run(":8080")
}
