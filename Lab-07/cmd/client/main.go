package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	pb "media-service/proto"
)

const apiKey = "secret-media-token"

func fmtTime(unix int64) string {
	return time.Unix(unix, 0).Format("2006-01-02 15:04:05")
}

func request() *pb.ProcessMediaRequest {
	return &pb.ProcessMediaRequest{
		ClientId:     "cli-client",
		Filename:     "input_video.mov",
		TargetFormat: pb.MediaFormat_MEDIA_FORMAT_MP4,
		QualityLevel: 85,
	}
}

// expectUnauthenticated виконує виклик і перевіряє, що сервер відмовив із кодом Unauthenticated.
func expectUnauthenticated(ctx context.Context, client pb.MediaServiceClient) {
	_, err := client.SubmitJob(ctx, request())
	if err == nil {
		fmt.Println("[WARN] Server accepted a call that should have been rejected!")
		return
	}
	if st, ok := status.FromError(err); ok && st.Code() == codes.Unauthenticated {
		fmt.Printf("[ERROR] Server responded with gRPC error: %v\n", err)
		fmt.Println("[INFO] Authentication enforcement verified successfully.")
		return
	}
	fmt.Printf("[ERROR] Unexpected error: %v\n", err)
}

func main() {
	addr := os.Getenv("GRPC_ADDR")
	if addr == "" {
		addr = "localhost:50051"
	}

	fmt.Println("=== Media Processing Service CLI Client ===")

	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("cannot create client: %v", err)
	}
	defer conn.Close()
	client := pb.NewMediaServiceClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Крок 1: негативні сценарії (без ключа та з неправильним ключем)
	fmt.Println("\n[Step 1] Attempting RPC call WITHOUT authentication metadata...")
	expectUnauthenticated(ctx, client)

	fmt.Println("\n[Step 1b] Attempting RPC call with an INVALID API key...")
	badCtx := metadata.NewOutgoingContext(ctx, metadata.Pairs("x-api-key", "wrong-key"))
	expectUnauthenticated(badCtx, client)

	// Крок 2: SubmitJob із коректними метаданими
	authCtx := metadata.NewOutgoingContext(ctx, metadata.Pairs("x-api-key", apiKey))

	fmt.Printf("\n[Step 2] Sending SubmitJob request with valid metadata (x-api-key: %s)...\n", apiKey)
	job, err := client.SubmitJob(authCtx, request())
	if err != nil {
		log.Fatalf("[ERROR] SubmitJob failed: %v (code=%s)", err, status.Code(err))
	}
	fmt.Println("[SUCCESS] Job created successfully:")
	fmt.Printf("  - Job ID:        %s\n", job.GetJobId())
	fmt.Printf("  - Initial State: %s\n", job.GetStatus())
	fmt.Printf("  - Submitted At:  %s\n", fmtTime(job.GetCreatedAt()))

	// Крок 3: Server Streaming
	fmt.Println("\n[Step 3] Subscribing to Server Streaming: TrackProgress...")
	stream, err := client.TrackProgress(authCtx, &pb.GetJobStatusRequest{JobId: job.GetJobId()})
	if err != nil {
		log.Fatalf("[ERROR] TrackProgress failed: %v", err)
	}
	for {
		upd, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			break // сервер завершив потік
		}
		if err != nil {
			log.Fatalf("[ERROR] stream error: %v (code=%s)", err, status.Code(err))
		}
		fmt.Printf("  [%d%%] %s\n", upd.GetProgressPercent(), upd.GetCurrentStage())
	}

	// Крок 4: фінальний статус
	fmt.Println("\n[Step 4] Checking final job status via GetJobStatus RPC...")
	st, err := client.GetJobStatus(authCtx, &pb.GetJobStatusRequest{JobId: job.GetJobId()})
	if err != nil {
		log.Fatalf("[ERROR] GetJobStatus failed: %v", err)
	}
	fmt.Printf("  - Current Status: %s\n", st.GetStatus())
	fmt.Printf("  - Progress:       %d%%\n", st.GetProgressPercent())
	fmt.Printf("  - Completed At:   %s\n", fmtTime(st.GetCompletedAt()))

	fmt.Println("\n=== Processing pipeline finished successfully ===")
}
