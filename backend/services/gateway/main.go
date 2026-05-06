package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"

	pb "sevisa/core/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Gateway struct {
	authClient pb.AuthServiceClient
	voteClient pb.VoteServiceClient
	auditClient pb.AuditServiceClient
}

// Middleware para manejar CORS de forma global y robusta
func enableCORS(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
		w.Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization")

		// Si es una petición de pre-vuelo (OPTIONS), respondemos OK y terminamos
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next(w, r)
	}
}

func (g *Gateway) handleAuth(w http.ResponseWriter, r *http.Request) {
	var req pb.AuthRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	res, err := g.authClient.Authenticate(context.Background(), &req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}

func (g *Gateway) handleVote(w http.ResponseWriter, r *http.Request) {
	var req pb.VoteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	res, err := g.voteClient.CastVote(context.Background(), &req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}

func (g *Gateway) handleAudit(w http.ResponseWriter, r *http.Request) {
	res, err := g.auditClient.GetChain(context.Background(), &pb.ChainRequest{Limit: 100})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}

func main() {
	authAddr := os.Getenv("AUTH_SVC_ADDR")
	if authAddr == "" { authAddr = "auth-service:50051" }
	
	voteAddr := os.Getenv("VOTE_SVC_ADDR")
	if voteAddr == "" { voteAddr = "vote-service:50052" }
	
	auditAddr := os.Getenv("AUDIT_SVC_ADDR")
	if auditAddr == "" { auditAddr = "audit-service:50053" }

	// Connect to gRPC services
	authConn, _ := grpc.Dial(authAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	voteConn, _ := grpc.Dial(voteAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	auditConn, _ := grpc.Dial(auditAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))

	g := &Gateway{
		authClient: pb.NewAuthServiceClient(authConn),
		voteClient: pb.NewVoteServiceClient(voteConn),
		auditClient: pb.NewAuditServiceClient(auditConn),
	}

	// Envolvemos todos los handlers con el middleware de CORS
	http.HandleFunc("/auth", enableCORS(g.handleAuth))
	http.HandleFunc("/vote", enableCORS(g.handleVote))
	http.HandleFunc("/audit", enableCORS(g.handleAudit))

	log.Println("API Gateway starting on :8080 with CORS support...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
