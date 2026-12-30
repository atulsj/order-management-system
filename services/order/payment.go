package main

import (
	"context"
	"log"
	"os"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"

	pb "github.com/atulsj/order-management-system/gen/paymentpb"
)

var payments pb.PaymentServiceClient

func initPayments() {
	conn, err := grpc.NewClient(os.Getenv("PAYMENT_ADDR"),
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatal(err)
	}
	payments = pb.NewPaymentServiceClient(conn)
}

func charge(ctx context.Context, ref string, amount int64) error {
	_, err := payments.Charge(ctx, &pb.ChargeRequest{OrderId: ref, AmountMinor: amount})
	return err
}

func refund(ctx context.Context, ref string, amount int64) error {
	_, err := payments.Refund(ctx, &pb.PaymentRequest{OrderId: ref})
	if status.Code(err) == codes.NotFound {
		return nil // order confirmed before this service existed
	}
	return err
}
