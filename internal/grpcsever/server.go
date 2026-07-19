package grpcsever

import (
	"github.com/JeongWoo-Seo/eth-web-svr/internal/pb"
	"google.golang.org/grpc"
)

type GasMonitoringServer struct {
	pb.UnimplementedGasPredictionServiceServer
}

func NewGasMonitoringServer() *GasMonitoringServer {
	return &GasMonitoringServer{}
}

func (g *GasMonitoringServer) UploadGasPredictions(stream grpc.ClientStreamingServer[pb.GasPredictionRequest, pb.GasPredictionResponse]) error {

}

func StartGRPCServer(port string, monitoringServer pb.GasPredictionServiceServer) {

}
