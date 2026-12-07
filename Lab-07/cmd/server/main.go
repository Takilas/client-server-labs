package main

import (
	"context"
	"log"
	"net"
	"os"
	"sync"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "media-service/proto"
)

const (
	listenAddr     = ":50051"
	defaultAPIKey  = "secret-media-token"
	statusQueued   = "QUEUED"
	statusRunning  = "PROCESSING"
	statusComplete = "COMPLETED"
)

// stageDelay — затримка між етапами імітації обробки (у тестах зменшується).
var stageDelay = 700 * time.Millisecond

type stage struct {
	percent int32
	name    string
}

var stages = []stage{
	{25, "Demuxing input stream"},
	{50, "Encoding video frames"},
	{75, "Remuxing audio and headers"},
	{100, "Process completed successfully"},
}

// job — завдання, що зберігається в пам'яті.
type job struct {
	id          string
	clientID    string
	filename    string
	format      pb.MediaFormat
	quality     int32
	status      string
	progress    int32
	createdAt   int64
	completedAt int64
}

// server реалізує pb.MediaServiceServer.
type server struct {
	pb.UnimplementedMediaServiceServer

	mu   sync.RWMutex
	jobs map[string]*job
}

func newServer() *server {
	return &server{jobs: make(map[string]*job)}
}

func (s *server) SubmitJob(ctx context.Context, req *pb.ProcessMediaRequest) (*pb.JobResponse, error) {
	if req.GetFilename() == "" {
		return nil, status.Error(codes.InvalidArgument, "filename is required")
	}
	if req.GetTargetFormat() == pb.MediaFormat_MEDIA_FORMAT_UNSPECIFIED {
		return nil, status.Error(codes.InvalidArgument, "target_format is required")
	}
	if q := req.GetQualityLevel(); q < 1 || q > 100 {
		return nil, status.Errorf(codes.InvalidArgument, "quality_level must be in range 1..100, got %d", q)
	}

	j := &job{
		id:        uuid.NewString(),
		clientID:  req.GetClientId(),
		filename:  req.GetFilename(),
		format:    req.GetTargetFormat(),
		quality:   req.GetQualityLevel(),
		status:    statusQueued,
		createdAt: time.Now().Unix(),
	}

	s.mu.Lock()
	s.jobs[j.id] = j
	s.mu.Unlock()

	log.Printf("[STORAGE] Job registered: ID=%s Filename=%s TargetFormat=%s Status=%s",
		j.id, j.filename, j.format, j.status)

	return &pb.JobResponse{JobId: j.id, Status: j.status, CreatedAt: j.createdAt}, nil
}

func (s *server) GetJobStatus(ctx context.Context, req *pb.GetJobStatusRequest) (*pb.JobStatusResponse, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	j, ok := s.jobs[req.GetJobId()]
	if !ok {
		return nil, status.Errorf(codes.NotFound, "job %q not found", req.GetJobId())
	}
	return &pb.JobStatusResponse{
		JobId:           j.id,
		Status:          j.status,
		ProgressPercent: j.progress,
		CompletedAt:     j.completedAt,
	}, nil
}

func (s *server) TrackProgress(req *pb.GetJobStatusRequest, stream pb.MediaService_TrackProgressServer) error {
	id := req.GetJobId()

	s.mu.RLock()
	j, ok := s.jobs[id]
	s.mu.RUnlock()
	if !ok {
		return status.Errorf(codes.NotFound, "job %q not found", id)
	}

	log.Printf("[STREAM] Client connected to track progress for JobID=%s", id)

	for _, st := range stages {
		select {
		case <-stream.Context().Done():
			log.Printf("[STREAM] Client disconnected, tracking stopped for JobID=%s", id)
			return status.Error(codes.Canceled, "Client canceled tracking")
		case <-time.After(stageDelay):
		}

		s.mu.Lock()
		j.progress = st.percent
		if st.percent == 100 {
			j.status = statusComplete
			j.completedAt = time.Now().Unix()
		} else {
			j.status = statusRunning
		}
		s.mu.Unlock()

		update := &pb.ProgressUpdate{
			JobId:           id,
			CurrentStage:    st.name,
			ProgressPercent: st.percent,
			IsCompleted:     st.percent == 100,
		}
		if err := stream.Send(update); err != nil {
			return err
		}
		log.Printf("[STREAM] JobID=%s -> Sent stage %q (%d%%)", id, st.name, st.percent)
	}

	log.Printf("[STREAM] Progress tracking finished for JobID=%s", id)
	return nil
}

// newGRPCServer збирає gRPC-сервер з інтерцепторами та зареєстрованим сервісом.
func newGRPCServer(apiKey string) *grpc.Server {
	g := grpc.NewServer(
		grpc.UnaryInterceptor(newUnaryInterceptor(apiKey)),
		grpc.StreamInterceptor(newStreamInterceptor(apiKey)),
	)
	pb.RegisterMediaServiceServer(g, newServer())
	return g
}

func main() {
	apiKey := defaultAPIKey
	if v := os.Getenv("API_KEY"); v != "" {
		apiKey = v
	}

	log.Printf("[SERVER] Starting Media Processing gRPC service on %s...", listenAddr)
	lis, err := net.Listen("tcp", listenAddr)
	if err != nil {
		log.Fatalf("[SERVER] cannot listen: %v", err)
	}
	if err := newGRPCServer(apiKey).Serve(lis); err != nil {
		log.Fatalf("[SERVER] serve error: %v", err)
	}
}
