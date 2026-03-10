package main

import (
	"context"
	"device-hub/middleware"
	"device-hub/proto"
	"device-hub/service"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	"google.golang.org/protobuf/encoding/protojson"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	service := service.NewDeviceHubService(os.Getenv("AUTH_HOST"))

	if err := runService(ctx, service); err != nil {
		log.Fatalf("service cannot be started: %v", err)
	}

	<-ctx.Done()
}

// getEnv gets an environment variable or returns a default value
func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

func runService(
	ctx context.Context,
	server proto.DeviceHubServer,
) error {
	g, ctx := errgroup.WithContext(ctx)

	httpAddress := ":8085"
	err := runHTTPServer(ctx, g, httpAddress, server)
	if err != nil {
		return err
	}
	log.Printf("http start at port %v", httpAddress)

	grpcAddress := ":9096"
	err = runGRPCServer(ctx, g, grpcAddress, server)
	if err != nil {
		return err
	}
	log.Printf("grpc start at port %v", grpcAddress)

	if err = g.Wait(); err != nil {
		log.Printf("error: %v", err)
	}

	return nil
}

func runHTTPServer(
	ctx context.Context,
	g *errgroup.Group,
	address string,
	server proto.DeviceHubServer,
) error {
	mux := runtime.NewServeMux(
		runtime.WithMarshalerOption(
			runtime.MIMEWildcard,
			&runtime.HTTPBodyMarshaler{
				Marshaler: &runtime.JSONPb{
					MarshalOptions: protojson.MarshalOptions{EmitUnpopulated: true},
				},
			},
		),
	)

	httpSvc := &http.Server{
		Addr: address,
		Handler: middleware.Handler(
			func(http.Handler) http.Handler { return mux },
			middleware.CheckAuth(),
		),
		//nolint:gomnd // 5 seconds timeout set for server to read http packets headers
		ReadHeaderTimeout: time.Second * 5, // prevents Slowloris attack
	}

	if err := proto.RegisterDeviceHubHandlerServer(ctx, mux, server); err != nil {
		log.Printf("unable to register pos server as http handler: %v", err)
		return err
	}

	g.Go(func() error {
		errLS := httpSvc.ListenAndServe()
		if errLS != nil && errLS != http.ErrServerClosed {
			log.Printf("unable to start http server: %v", errLS)
			return errLS
		}

		return nil
	})

	g.Go(func() error {
		<-ctx.Done()
		e := httpSvc.Shutdown(context.Background())
		if e == nil || !errors.Is(e, http.ErrServerClosed) {
			log.Printf("http server stopped")
			return nil
		}

		return fmt.Errorf("httpSvc.Shutdown: %w", e)
	})

	return nil
}

func runGRPCServer(
	ctx context.Context,
	g *errgroup.Group,
	address string,
	server proto.DeviceHubServer,
) error {
	listener, err := net.Listen("tcp", address)
	if err != nil {
		log.Printf("cannot start tcp listener: %s", err)
		return err
	}

	grpcServer := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			middleware.CheckAuthGRPC(),
		),
	)

	proto.RegisterDeviceHubServer(grpcServer, server)

	reflection.Register(grpcServer)

	g.Go(func() error {
		e := grpcServer.Serve(listener)
		if e != nil && !errors.Is(e, grpc.ErrServerStopped) {
			log.Printf("unable to start grpc server: %v", e)
			return e
		}

		return nil
	})

	g.Go(func() error {
		<-ctx.Done()
		grpcServer.GracefulStop()
		log.Printf("grpc server stopped")
		return nil
	})

	return nil
}
