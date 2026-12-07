package main

import (
	"context"
	"crypto/subtle"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"
)

// checkAPIKey перевіряє заголовок x-api-key у вхідних метаданих.
func checkAPIKey(ctx context.Context, expected string) error {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return status.Error(codes.Unauthenticated, "Invalid or missing API key")
	}
	keys := md.Get("x-api-key")
	if len(keys) == 0 || subtle.ConstantTimeCompare([]byte(keys[0]), []byte(expected)) != 1 {
		return status.Error(codes.Unauthenticated, "Invalid or missing API key")
	}
	return nil
}

func clientAddr(ctx context.Context) string {
	if p, ok := peer.FromContext(ctx); ok {
		return p.Addr.String()
	}
	return "unknown"
}

func authLabel(err error) string {
	if status.Code(err) == codes.Unauthenticated {
		return "REJECTED"
	}
	return "SUCCESS"
}

// newUnaryInterceptor: автентифікація + логування та хронометраж Unary-викликів.
func newUnaryInterceptor(apiKey string) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		start := time.Now()
		client := clientAddr(ctx)

		var resp any
		err := checkAPIKey(ctx, apiKey)
		authResult := authLabel(err)
		if err == nil {
			resp, err = handler(ctx, req)
		}

		log.Printf("[INTERCEPTOR] Unary call Method=%s Client=%s Auth=%s Status=%s Duration=%v",
			info.FullMethod, client, authResult, status.Code(err), time.Since(start))
		return resp, err
	}
}

// newStreamInterceptor захищає потокові методи тим самим ключем.
func newStreamInterceptor(apiKey string) grpc.StreamServerInterceptor {
	return func(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		start := time.Now()
		client := clientAddr(ss.Context())

		err := checkAPIKey(ss.Context(), apiKey)
		authResult := authLabel(err)
		if err == nil {
			err = handler(srv, ss)
		}

		log.Printf("[INTERCEPTOR] Stream call Method=%s Client=%s Auth=%s Status=%s Duration=%v",
			info.FullMethod, client, authResult, status.Code(err), time.Since(start))
		return err
	}
}
