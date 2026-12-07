package main

import (
	"context"
	"errors"
	"io"
	"net"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	pb "media-service/proto"
)

const testKey = "test-key"

func start(t *testing.T) (pb.MediaServiceClient, func()) {
	t.Helper()
	stageDelay = 20 * time.Millisecond
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	g := newGRPCServer(testKey)
	go g.Serve(lis)
	conn, err := grpc.NewClient(lis.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	return pb.NewMediaServiceClient(conn), func() { conn.Close(); g.Stop() }
}

func authed(ctx context.Context) context.Context {
	return metadata.NewOutgoingContext(ctx, metadata.Pairs("x-api-key", testKey))
}

func req() *pb.ProcessMediaRequest {
	return &pb.ProcessMediaRequest{ClientId: "t", Filename: "a.mov", TargetFormat: pb.MediaFormat_MEDIA_FORMAT_MP4, QualityLevel: 80}
}

func TestAuth(t *testing.T) {
	c, stop := start(t)
	defer stop()
	ctx := context.Background()

	if _, err := c.SubmitJob(ctx, req()); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("без ключа: %v", err)
	}
	bad := metadata.NewOutgoingContext(ctx, metadata.Pairs("x-api-key", "nope"))
	if _, err := c.SubmitJob(bad, req()); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("неправильний ключ: %v", err)
	}
	if _, err := c.SubmitJob(authed(ctx), req()); err != nil {
		t.Fatalf("правильний ключ: %v", err)
	}
	// стрім теж захищений
	s, _ := c.TrackProgress(ctx, &pb.GetJobStatusRequest{JobId: "x"})
	if _, err := s.Recv(); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("стрім без ключа: %v", err)
	}
}

func TestSubmitGetNotFoundValidation(t *testing.T) {
	c, stop := start(t)
	defer stop()
	ctx := authed(context.Background())

	j, err := c.SubmitJob(ctx, req())
	if err != nil || j.GetStatus() != "QUEUED" || j.GetJobId() == "" {
		t.Fatalf("submit: %v %v", j, err)
	}
	st, err := c.GetJobStatus(ctx, &pb.GetJobStatusRequest{JobId: j.GetJobId()})
	if err != nil || st.GetStatus() != "QUEUED" {
		t.Fatalf("get: %v %v", st, err)
	}
	if _, err := c.GetJobStatus(ctx, &pb.GetJobStatusRequest{JobId: "missing"}); status.Code(err) != codes.NotFound {
		t.Fatalf("not found: %v", err)
	}
	bad := req()
	bad.QualityLevel = 500
	if _, err := c.SubmitJob(ctx, bad); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("validation: %v", err)
	}
}

func TestStreamCompletes(t *testing.T) {
	c, stop := start(t)
	defer stop()
	ctx := authed(context.Background())

	j, _ := c.SubmitJob(ctx, req())
	s, err := c.TrackProgress(ctx, &pb.GetJobStatusRequest{JobId: j.GetJobId()})
	if err != nil {
		t.Fatal(err)
	}
	var last *pb.ProgressUpdate
	n := 0
	for {
		u, err := s.Recv()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		last, n = u, n+1
	}
	if n != 4 || !last.GetIsCompleted() || last.GetProgressPercent() != 100 {
		t.Fatalf("n=%d last=%v", n, last)
	}
	st, _ := c.GetJobStatus(ctx, &pb.GetJobStatusRequest{JobId: j.GetJobId()})
	if st.GetStatus() != "COMPLETED" || st.GetProgressPercent() != 100 || st.GetCompletedAt() == 0 {
		t.Fatalf("final: %v", st)
	}
}

func TestStreamCancel(t *testing.T) {
	c, stop := start(t)
	defer stop()
	stageDelay = 300 * time.Millisecond
	ctx, cancel := context.WithCancel(authed(context.Background()))

	j, _ := c.SubmitJob(ctx, req())
	s, _ := c.TrackProgress(ctx, &pb.GetJobStatusRequest{JobId: j.GetJobId()})
	cancel()
	if _, err := s.Recv(); status.Code(err) != codes.Canceled {
		t.Fatalf("очікувався Canceled: %v", err)
	}
}
