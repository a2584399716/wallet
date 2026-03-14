package andler

import (
	"context"
	"errors"

	pb "wallet/grpc/proto"
	"wallet/service"

	"github.com/shopspring/decimal"
)

type WalletGRPCServer struct {
	pb.UnimplementedWalletServiceServer
}

func (s *WalletGRPCServer) CreateWallet(ctx context.Context, req *pb.CreateWalletRequest) (*pb.CreateWalletResponse, error) {
	wallet := service.CreateWallet(ctx)
	return &pb.CreateWalletResponse{Wallet: &pb.Wallet{Id: wallet.ID.String(), Balance: wallet.Balance.String()}}, nil
}

func (s *WalletGRPCServer) GetWallet(ctx context.Context, req *pb.GetWalletRequest) (*pb.GetWalletResponse, error) {
	wallet, err := service.GetWallet(ctx, req.WalletId)
	if err != nil {
		return nil, err
	}
	return &pb.GetWalletResponse{Wallet: &pb.Wallet{Id: wallet.ID.String(), Balance: wallet.Balance.String()}}, nil
}

func (s *WalletGRPCServer) AddChips(ctx context.Context, req *pb.AddChipsRequest) (*pb.AddChipsResponse, error) {
	amount, err := decimal.NewFromString(req.Amount)
	if err != nil {
		return nil, errors.New("invalid amount format")
	}
	wallet, err := service.AddChips(ctx, req.WalletId, amount)
	if err != nil {
		return nil, err
	}
	return &pb.AddChipsResponse{Wallet: &pb.Wallet{Id: wallet.ID.String(), Balance: wallet.Balance.String()}}, nil
}

func (s *WalletGRPCServer) Transfer(ctx context.Context, req *pb.TransferRequest) (*pb.TransferResponse, error) {
	amount, err := decimal.NewFromString(req.Amount)
	if err != nil {
		return nil, errors.New("invalid amount format")
	}

	err = service.Transfer(ctx, req.FromWalletId, req.ToWalletId, amount)
	if err != nil {
		return nil, err
	}

	return &pb.TransferResponse{Message: "transfer successful"}, nil
}
