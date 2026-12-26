package main

import (
	"context"
	"errors"
	"io"
	"log"
	"net"
	"strings"

	"github.com/SergeyKo17/tamper/demo/echo/echopb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

type echoServer struct {
	echopb.UnimplementedEchoServer
}

func (echoServer) Say(_ context.Context, req *echopb.SayRequest) (*echopb.SayResponse, error) {
	return &echopb.SayResponse{Text: req.GetText()}, nil
}

// ServerStream echoes the request three times.
func (echoServer) ServerStream(
	req *echopb.SayRequest,
	stream grpc.ServerStreamingServer[echopb.SayResponse],
) error {
	for range 3 {
		if err := stream.Send(&echopb.SayResponse{Text: req.GetText()}); err != nil {
			return err
		}
	}

	return nil
}

// ClientStream joins incoming messages into a single response.
func (echoServer) ClientStream(
	stream grpc.ClientStreamingServer[echopb.SayRequest, echopb.SayResponse],
) error {
	var texts []string

	for {
		req, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			return stream.SendAndClose(&echopb.SayResponse{
				Text: strings.Join(texts, " "),
			})
		}
		if err != nil {
			return err
		}

		texts = append(texts, req.GetText())
	}
}

// BidiStream echoes each message as it arrives.
func (echoServer) BidiStream(
	stream grpc.BidiStreamingServer[echopb.SayRequest, echopb.SayResponse],
) error {
	for {
		req, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}

		if err := stream.Send(&echopb.SayResponse{Text: req.GetText()}); err != nil {
			return err
		}
	}
}

const addr = "0.0.0.0:50051"

func main() {
	// Inside the container the proxy reaches the mock over the compose
	// network, so loopback would not do.
	var lc net.ListenConfig
	//nolint:gosec // G102: demo stack only
	lis, err := lc.Listen(context.Background(), "tcp", addr)
	if err != nil {
		log.Fatalf("listen %s: %v", addr, err)
	}

	srv := grpc.NewServer()
	echopb.RegisterEchoServer(srv, echoServer{})
	reflection.Register(srv)

	log.Printf("echo listening on %s", addr)
	if err := srv.Serve(lis); err != nil {
		log.Fatalf("serve: %v", err)
	}
}
