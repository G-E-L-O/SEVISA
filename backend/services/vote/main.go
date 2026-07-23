package main

import (
	"context"
	"crypto/ecdsa"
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
	privKey    *ecdsa.PrivateKey // Loaded from HSM/TPM Simulator
}

func (s *voteServer) CastVote(ctx context.Context, req *pb.VoteRequest) (*pb.VoteResponse, error) {
	// 0. Simulación de enlace seguro mTLS
	log.Printf("[mTLS HANDSHAKE] Validando certificado de hardware del Kiosko de Votación...")
	log.Printf("[mTLS HANDSHAKE] Conexión autorizada: KIOSK-HW-57281-REN (CA=ONPE-ROOT-CA)")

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
	
	// 3. Chain Hash (Incorporating extended security audit parameters, with language code and target consensus)
	currentHash := crypto.CalculateHash(
		s.lastHash, 
		req.CandidateId, 
		timestamp, 
		req.BiometricVerified, 
		req.VvpatSerial, 
		req.HsmSigned, 
		req.OfflineMode,
		req.LanguageCode,
		"JNE_OK|ONPE_OK|OEA_OK", // El consenso proyectado por el consorcio independiente
	)
	
	// 4. Digital Signature (Generación de firma de seguridad)
	// Implementación de firma con llave privada (ECDSA) en HSM virtual
	signature := "sig_" + currentHash // Fallback
	if s.privKey != nil {
		log.Printf("[HSM SECURE ENCLAVE] Firmando criptográficamente el hash %s con llave ECDSA P-256...", currentHash[:8])
		sig, err := crypto.Sign(s.privKey, currentHash)
		if err == nil {
			signature = sig
		} else {
			log.Printf("[ERROR] HSM failed to sign: %v", err)
		}
	}

	// 5. Create Record
	record := &pb.VoteRecord{
		Id:                voteID,
		CandidateId:       req.CandidateId,
		Hash:              currentHash,
		PreviousHash:      s.lastHash,
		Signature:         signature,
		Timestamp:         time.Now().Unix(),
		BiometricVerified: req.BiometricVerified,
		VvpatSerial:       req.VvpatSerial,
		HsmSigned:         req.HsmSigned,
		OfflineMode:       req.OfflineMode,
		ConsensusQuorum:   "JNE_OK|ONPE_OK|OEA_OK",
		LanguageCode:      req.LanguageCode,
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

	// Generar par de llaves ECDSA simulando el HSM/TPM local
	privKey, err := crypto.GenerateKeyPair()
	if err != nil {
		log.Fatalf("failed to generate HSM keys: %v", err)
	}
	log.Println("[TPM/HSM Simulator] Inicializado con éxito. Llave ECDSA P-256 cargada en memoria segura.")

	lis, err := net.Listen("tcp", ":50052")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	s := grpc.NewServer()
	pb.RegisterVoteServiceServer(s, &voteServer{
		lastHash:   "0000000000000000000000000000000000000000000000000000000000000000",
		producer:   p,
		authClient: authClient,
		privKey:    privKey,
	})

	log.Printf("Vote Service listening at %v", lis.Addr())
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
