package grpcserver

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/JeongWoo-Seo/eth-web-svr/internal/pb"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type AuthServer struct {
	pb.UnimplementedAuthServiceServer
	clients   map[string][]byte
	symmetric []byte

	issuer   string
	audience string

	accessTokenTTL time.Duration
}

func NewAuthServer(symmetricKeyString string, issuer, audience string, accessTokenTTL time.Duration) *AuthServer {
	return &AuthServer{
		clients:        make(map[string][]byte),
		symmetric:      []byte(symmetricKeyString),
		issuer:         issuer,
		audience:       audience,
		accessTokenTTL: accessTokenTTL,
	}
}

func (s *AuthServer) AddClient(clientID string, clientSecret string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(clientSecret), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash client secret: %w", err)
	}
	s.clients[clientID] = hash

	return nil
}

func (s *AuthServer) Authenticate(ctx context.Context, req *pb.AuthenticateRequest) (*pb.AuthenticateResponse, error) {
	if err := validAuthenticateRequest(req); err != nil {
		return nil, err
	}

	storedHash, ok := s.clients[req.GetClientId()]
	if !ok {
		return nil, errors.New("invalid client credentials")
	}

	if err := bcrypt.CompareHashAndPassword(storedHash, []byte(req.GetClientSecret())); err != nil {
		return nil, errors.New("invalid client credentials")
	}

	now := time.Now()
	expiresAt := now.Add(s.accessTokenTTL)

	claims := jwt.MapClaims{
		"sub": req.GetClientId(),
		"iss": s.issuer,
		"aud": s.audience,
		"iat": now.Unix(),
		"exp": expiresAt.Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedToken, err := token.SignedString(s.symmetric)
	if err != nil {
		return nil, fmt.Errorf("failed to sign access token: %w", err)
	}

	return &pb.AuthenticateResponse{
		AccessToken: signedToken,
	}, nil
}

func validAuthenticateRequest(req *pb.AuthenticateRequest) error {
	if req == nil {
		return errors.New("request is required")
	}

	if req.GetClientId() == "" {
		return errors.New("client id is required")
	}

	if req.GetClientSecret() == "" {
		return errors.New("client secret is required")
	}

	return nil
}
