package grpcserver

import (
	"context"
	"errors"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

const authMethod = "/auth.AuthService/Authenticate"

type JWTValidator struct {
	symmetric []byte
	issuer    string
	audience  string
}

func NewJWTValidator(symeticKey, issuer, audience string) *JWTValidator {
	return &JWTValidator{
		symmetric: []byte(symeticKey),
		issuer:    issuer,
		audience:  audience,
	}
}

func (v *JWTValidator) Validate(tokenString string) error {
	// 토큰 검증 jwt.Parse 내부에서 expire 등을 검증
	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (any, error) {
		if t.Method != jwt.SigningMethodHS256 {
			return nil, errors.New("unexpected signing method")
		}
		return v.symmetric, nil
	},
		jwt.WithIssuer(v.issuer),
		jwt.WithAudience(v.audience),
	)
	if err != nil {
		return err
	}

	if !token.Valid {
		return errors.New("invalid token")
	}

	return nil
}

func UnaryAuthInterceptor(validator *JWTValidator) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
		//access token 생성을 위한 unary는 인증없이 진행
		if info.FullMethod == authMethod {
			return handler(ctx, req)
		}

		if err := authenticateContext(ctx, validator); err != nil {
			return nil, err
		}

		return handler(ctx, req)
	}
}

func StreamAuthInterceptor(validator *JWTValidator) grpc.StreamServerInterceptor {
	return func(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		if err := authenticateContext(ss.Context(), validator); err != nil {
			return err
		}

		return handler(srv, ss)
	}
}

func authenticateContext(ctx context.Context, validator *JWTValidator) error {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return status.Error(codes.Unauthenticated, "missing metadata")
	}

	values := md.Get("authorization")
	if len(values) == 0 {
		return status.Error(codes.Unauthenticated, "missing authorization")
	}

	authHeader := values[0]
	parts := strings.SplitN(authHeader, " ", 2)

	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return status.Error(codes.Unauthenticated, "invalid authorization header")
	}

	token := strings.TrimSpace(parts[1])
	if token == "" {
		return status.Error(codes.Unauthenticated, "empty access token")
	}

	if err := validator.Validate(token); err != nil {
		return status.Error(codes.Unauthenticated, "invalid access token")
	}

	return nil
}
