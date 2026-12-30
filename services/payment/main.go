package main

import (
	"context"
	"errors"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/atulsj/order-management-system/gen/paymentpb"
)

var db *pgxpool.Pool

type server struct {
	pb.UnimplementedPaymentServiceServer
}

func internal(err error) error {
	log.Println(err)
	return status.Error(codes.Internal, "internal error")
}

func find(ctx context.Context, orderID string) (*pb.Payment, error) {
	p := &pb.Payment{OrderId: orderID}
	err := db.QueryRow(ctx, `SELECT amount_minor, status FROM payments.payments
		WHERE order_id = $1`, orderID).Scan(&p.AmountMinor, &p.Status)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, status.Error(codes.NotFound, "payment not found")
	}
	if err != nil {
		return nil, internal(err)
	}
	return p, nil
}

func (server) Charge(ctx context.Context, req *pb.ChargeRequest) (*pb.Payment, error) {
	if req.GetOrderId() == "" || req.GetAmountMinor() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}
	_, err := db.Exec(ctx, `INSERT INTO payments.payments (order_id, amount_minor)
		VALUES ($1, $2) ON CONFLICT DO NOTHING`, req.GetOrderId(), req.GetAmountMinor())
	if err != nil {
		return nil, internal(err)
	}
	p, err := find(ctx, req.GetOrderId())
	if err != nil {
		return nil, err
	}
	if p.AmountMinor != req.GetAmountMinor() || p.Status != "CHARGED" {
		return nil, status.Error(codes.FailedPrecondition, "conflicts with earlier payment")
	}
	return p, nil
}

func (server) Refund(ctx context.Context, req *pb.PaymentRequest) (*pb.Payment, error) {
	_, err := db.Exec(ctx, `UPDATE payments.payments SET status = 'REFUNDED'
		WHERE order_id = $1`, req.GetOrderId())
	if err != nil {
		return nil, internal(err)
	}
	return find(ctx, req.GetOrderId())
}

func (server) GetPayment(ctx context.Context, req *pb.PaymentRequest) (*pb.Payment, error) {
	return find(ctx, req.GetOrderId())
}

func main() {
	var err error
	db, err = pgxpool.New(context.Background(), os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	lis, err := net.Listen("tcp", ":9090")
	if err != nil {
		log.Fatal(err)
	}
	s := grpc.NewServer()
	pb.RegisterPaymentServiceServer(s, server{})

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		s.GracefulStop()
	}()
	log.Println("payment listening on :9090")
	if err := s.Serve(lis); err != nil {
		log.Fatal(err)
	}
}
