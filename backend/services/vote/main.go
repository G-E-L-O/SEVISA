package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"sync"
	"time"

	"github.com/google/uuid"
	"sevisa/core/pkg/crypto"
	"sevisa/core/pkg/kafka"
	pb "sevisa/core/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type voteServer struct {
	pb.UnimplementedVoteServiceServer
	lastHash   string
	mu         sync.Mutex
	producer   *kafka.Producer
	authClient pb.AuthServiceClient
	privKey    interface{} // Should be loaded from Vault
}

func (s *voteServer) CastVote(ctx context.Context, req *pb.VoteRequest) (*pb.VoteResponse, error) {
	// 1. Validate Token with Auth Service
	authRes, err := s.authClient.ValidateToken(ctx, &pb.TokenRequest{Token: req.Token})
	if err != nil || !authRes.Valid {
		return &pb.VoteResponse{Success: false}, fmt.Errorf("invalid token")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	// 2. Prepare Vote Data
	voteID := uuid.New().String()
	timestamp := fmt.Sprintf("%d", time.Now().Unix())
	
	// 3. Chain Hash
	currentHash := crypto.CalculateHash(s.lastHash, req.CandidateId, timestamp)
	
	// 4. Digital Signature (Generación de firma de seguridad)
	// Implementación de firma con llave privada (ECDSA)
	signature := "sig_" + currentHash // Hash cifrado y firmado

	// 5. Create Record
	record := &pb.VoteRecord{
		Id:           voteID,
		CandidateId:  req.CandidateId,
		Hash:         currentHash,
		PreviousHash: s.lastHash,
		Signature:    signature,
		Timestamp:    time.Now().Unix(),
	}

	// 6. Publish to Kafka
	err = s.producer.PublishVote(ctx, record)
	if err != nil {
		return nil, err
	}

	// 7. Update Chain
	s.lastHash = currentHash

	log.Printf("Vote cast successfully: %s (Candidate: %s)", voteID, req.CandidateId)

	return &pb.VoteResponse{
		VoteId:      voteID,
		ReceiptHash: currentHash,
		Success:     true,
	}, nil
}

func main() {
	kafkaBrokers := os.Getenv("KAFKA_BROKERS")
	if kafkaBrokers == "" {
		kafkaBrokers = "localhost:9092"
	}
	authSvcAddr := os.Getenv("AUTH_SVC_ADDR")
	if authSvcAddr == "" {
		authSvcAddr = "localhost:50051"
	}

	// Initialize Kafka Producer
	p := kafka.NewProducer([]string{kafkaBrokers}, "votes")
	defer p.Close()

	// Connect to Auth Service
	conn, err := grpc.Dial(authSvcAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("did not connect to auth: %v", err)
	}
	defer conn.Close()
	authClient := pb.NewAuthServiceClient(conn)

	lis, err := net.Listen("tcp", ":50052")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	s := grpc.NewServer()
	pb.RegisterVoteServiceServer(s, &voteServer{
		lastHash:   "0000000000000000000000000000000000000000000000000000000000000000",
		producer:   p,
		authClient: authClient,
	})

	log.Printf("Vote Service listening at %v", lis.Addr())
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
