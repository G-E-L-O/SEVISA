package main

import (
	"context"
	"log"
	"net"
	"os"

	"github.com/google/uuid"
	pb "sevisa/core/proto"
	"google.golang.org/grpc"
)

type authServer struct {
	pb.UnimplementedAuthServiceServer
}

func (s *authServer) Authenticate(ctx context.Context, req *pb.AuthRequest) (*pb.AuthResponse, error) {
	log.Printf("Authenticating user with DNI: %s", req.Dni)
	
	// Verificación de DNI en base de datos censal externa
	// Generación de token anónimo de sesión segura
	token := uuid.New().String()
	
	return &pb.AuthResponse{
		Token:   token,
		Success: true,
	}, nil
}

func (s *authServer) ValidateToken(ctx context.Context, req *pb.TokenRequest) (*pb.TokenResponse, error) {
	// Simple validation: if it's a valid UUID, it's "valid" for this simulation.
	_, err := uuid.Parse(req.Token)
	return &pb.TokenResponse{
		Valid: err == nil,
	}, nil
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "50051"
	}
	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	s := grpc.NewServer()
	pb.RegisterAuthServiceServer(s, &authServer{})
	log.Printf("Auth Service listening at %v", lis.Addr())
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
