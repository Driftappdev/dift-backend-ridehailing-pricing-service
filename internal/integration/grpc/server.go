package grpcintegration

import (
	"net"

	"google.golang.org/grpc"
)

func NewTCPListener(addr string) (net.Listener, error) {
	return net.Listen("tcp", addr)
}

func NewServer(interceptors []grpc.UnaryServerInterceptor) *grpc.Server {
	if len(interceptors) == 0 {
		return grpc.NewServer()
	}
	return grpc.NewServer(grpc.ChainUnaryInterceptor(interceptors...))
}
