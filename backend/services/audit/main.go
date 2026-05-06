package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"log"
	"net"
	"os"

	_ "github.com/lib/pq"
	"sevisa/core/pkg/kafka"
	pb "sevisa/core/proto"
	"google.golang.org/grpc"
)

type auditServer struct {
	pb.UnimplementedAuditServiceServer
	db *sql.DB
}

func (s *auditServer) GetChain(ctx context.Context, req *pb.ChainRequest) (*pb.ChainResponse, error) {
	rows, err := s.db.Query("SELECT id, candidate_id, hash, previous_hash, signature, timestamp FROM votes ORDER BY timestamp DESC LIMIT $1", req.Limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []*pb.VoteRecord
	for rows.Next() {
		var r pb.VoteRecord
		if err := rows.Scan(&r.Id, &r.CandidateId, &r.Hash, &r.PreviousHash, &r.Signature, &r.Timestamp); err != nil {
			return nil, err
		}
		records = append(records, &r)
	}

	return &pb.ChainResponse{Records: records}, nil
}

func startConsumer(db *sql.DB) {
	kafkaBrokers := os.Getenv("KAFKA_BROKERS")
	if kafkaBrokers == "" {
		kafkaBrokers = "localhost:9092"
	}
	c := kafka.NewConsumer([]string{kafkaBrokers}, "votes", "audit-group")
	defer c.Close()

	log.Println("Audit consumer started...")
	for {
		msg, err := c.ReadVote(context.Background())
		if err != nil {
			log.Printf("error reading message: %v", err)
			continue
		}

		var vote pb.VoteRecord
		if err := json.Unmarshal(msg.Value, &vote); err != nil {
			log.Printf("error unmarshaling vote: %v", err)
			continue
		}

		_, err = db.Exec("INSERT INTO votes (id, candidate_id, hash, previous_hash, signature, timestamp) VALUES ($1, $2, $3, $4, $5, $6)",
			vote.Id, vote.CandidateId, vote.Hash, vote.PreviousHash, vote.Signature, vote.Timestamp)
		if err != nil {
			log.Printf("error persisting vote: %v", err)
			continue
		}

		log.Printf("Audit: Persisted vote %s", vote.Id)
	}
}

func main() {
	// Connect to DB
	connStr := os.Getenv("DB_URL")
	if connStr == "" {
		connStr = "postgres://sevisa:sevisapassword@localhost:5433/sevisa_audit?sslmode=disable"
	}
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatalf("failed to connect to db: %v", err)
	}
	defer db.Close()

	// Initialize Table
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS votes (
		id TEXT PRIMARY KEY,
		candidate_id TEXT,
		hash TEXT,
		previous_hash TEXT,
		signature TEXT,
		timestamp BIGINT
	)`)
	if err != nil {
		log.Fatalf("failed to create table: %v", err)
	}

	go startConsumer(db)

	lis, err := net.Listen("tcp", ":50053")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	s := grpc.NewServer()
	pb.RegisterAuditServiceServer(s, &auditServer{db: db})

	log.Printf("Audit Service listening at %v", lis.Addr())
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
