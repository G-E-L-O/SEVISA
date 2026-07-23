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
	
	// 1. Simulación de chequeo en el Padrón Electoral Oficial del Estado
	// En un escenario real, esto valida si el ciudadano está habilitado para votar y si ya votó.
	if req.Dni == "00000000" || len(req.Dni) != 8 {
		log.Printf("[PADRÓN ELECTORAL] RECHAZADO: DNI %s no figura en el padrón electoral oficial.", req.Dni)
		return &pb.AuthResponse{
			Success:      false,
			PadronStatus: "NO_EMPADRONADO",
		}, nil
	}
	
	if req.Dni == "99999999" {
		log.Printf("[PADRÓN ELECTORAL] RECHAZADO: DNI %s figura como ciudadano fallecido / inhabilitado.", req.Dni)
		return &pb.AuthResponse{
			Success:      false,
			PadronStatus: "INHABILITADO",
		}, nil
	}

	// 2. Simulación de verificación biométrica en base de datos de RENIEC externa
	if req.BiometricHash != "" {
		log.Printf("[RENIEC API] Validando huella dactilar/facial biométrica para DNI %s...", req.Dni)
		log.Printf("[RENIEC API] Coincidencia del 99.8%%. Identidad de ciudadano confirmada.")
	} else {
		log.Printf("[WARNING] Intento de autenticación sin validación biométrica para DNI %s", req.Dni)
	}
	
	// Generación de token anónimo de sesión segura
	token := uuid.New().String()
	
	return &pb.AuthResponse{
		Token:        token,
		Success:      true,
		PadronStatus: "HABILITADO",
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
