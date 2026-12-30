package main

import (
	"context"
	"errors"
	"log"
	"net"

	"github.com/jackc/pgx/v5/pgconn"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"

        pb "github.com/atulsj/order-management-system/gen/inventorypb"
)

type grpcServer struct {
	pb.UnimplementedInventoryServiceServer
}

func (grpcServer) ReserveStock(ctx context.Context, req *pb.ReserveStockRequest) (*pb.ReserveStockResponse, error) {
	invalid := status.Error(codes.InvalidArgument, "invalid request")
	if req.GetOrderId() == "" || len(req.GetItems()) == 0 {
		return nil, invalid
	}
	var items []Item
	seen := map[int64]bool{}
	for _, it := range req.GetItems() {
		id, qty := it.GetProductId(), it.GetQuantity()
		if id <= 0 || qty <= 0 || seen[id] {
			return nil, invalid
		}
		seen[id] = true
		items = append(items, Item{ProductID: id, Quantity: qty})
	}
	if err := reserveStock(ctx, req.GetOrderId(), items); err != nil {
		return nil, toStatus(err)
	}
	return &pb.ReserveStockResponse{}, nil
}

func (grpcServer) ReleaseStock(ctx context.Context, req *pb.ReleaseStockRequest) (*pb.ReleaseStockResponse, error) {
	if req.GetOrderId() == "" {
		return nil, status.Error(codes.InvalidArgument, "order_id required")
	}
	if err := releaseStock(ctx, req.GetOrderId()); err != nil {
		return nil, toStatus(err)
	}
	return &pb.ReleaseStockResponse{}, nil
}

func toStatus(err error) error {
	var pgErr *pgconn.PgError
	switch {
	case errors.Is(err, ErrNoStock):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, ErrConflict):
		return status.Error(codes.AlreadyExists, err.Error())
	case errors.As(err, &pgErr) && pgErr.Code == "23503":
		return status.Error(codes.NotFound, "product not found")
	}
	log.Println(err)
	return status.Error(codes.Internal, "internal error")
}

func startGRPC() {
	lis, err := net.Listen("tcp", ":9090")
	if err != nil {
		log.Fatal(err)
	}
	s := grpc.NewServer()
	pb.RegisterInventoryServiceServer(s, grpcServer{})
	reflection.Register(s) // lets grpcurl discover the methods
	go func() { log.Fatal(s.Serve(lis)) }()
}

func (grpcServer) GetProducts(ctx context.Context, req *pb.GetProductsRequest) (*pb.GetProductsResponse, error) {
	ids := req.GetProductIds()
	if len(ids) == 0 || len(ids) > 100 {
		return nil, status.Error(codes.InvalidArgument, "send 1 to 100 ids")
	}
	rows, err := db.Query(ctx, `SELECT id, name, price_minor, available
		FROM inventory.products WHERE id = ANY($1)`, ids)
	if err != nil {
		return nil, toStatus(err)
	}
	defer rows.Close()

	res := &pb.GetProductsResponse{}
	for rows.Next() {
		p := &pb.ProductInfo{}
		if err := rows.Scan(&p.Id, &p.Name, &p.PriceMinor, &p.Available); err != nil {
			return nil, toStatus(err)
		}
		res.Products = append(res.Products, p)
	}
	if err := rows.Err(); err != nil {
		return nil, toStatus(err)
	}
	return res, nil
}
