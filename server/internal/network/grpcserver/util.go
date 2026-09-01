package grpcserver

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"os"

	"github.com/JeongWoo-Seo/eth-web-svr/internal/pb"
	"github.com/JeongWoo-Seo/eth-web-svr/internal/store"
	"google.golang.org/grpc/credentials"
	"google.golang.org/protobuf/proto"
)

const (
	caCertFile     = "../../certs/ca/cert.pem"
	serverCertFile = "../../certs/server/cert.pem"
	serverKeyFile  = "../../certs/server/key.pem"
)

func response(success bool, message string, code pb.ResponseCode) *pb.CommonResponse {
	return &pb.CommonResponse{
		Success: success,
		Message: message,
		Code:    code,
	}
}

func extractEvent(req *pb.GasPredictionStream) (proto.Message, string) {
	switch {
	case req.GetPrediction() != nil:
		return req.GetPrediction(), store.TypeGasPrediction

	case req.GetGap() != nil:
		return req.GetGap(), store.TypeConnectionGap

	default:
		return nil, ""
	}
}

func loadTLSCredentials() (credentials.TransportCredentials, error) {
	pemClientCA, err := os.ReadFile(caCertFile)
	if err != nil {
		return nil, err
	}

	certPool := x509.NewCertPool()
	if !certPool.AppendCertsFromPEM(pemClientCA) {
		return nil, fmt.Errorf("failed to add client CA's certificate")
	}

	serverCert, err := tls.LoadX509KeyPair(serverCertFile, serverKeyFile)
	if err != nil {
		return nil, err
	}

	config := &tls.Config{
		Certificates: []tls.Certificate{serverCert},
		ClientAuth:   tls.RequireAndVerifyClientCert,
		ClientCAs:    certPool,
	}

	return credentials.NewTLS(config), nil
}
