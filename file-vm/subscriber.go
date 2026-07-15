package main

import (
	"fmt"
	"net"
	"net/rpc"
	"net/rpc/jsonrpc"
)

type AlertService struct{}

func (s *AlertService) Notify(msg string, reply *string) error {
	fmt.Println("===================================")
	fmt.Println("ALERT RECEIVED FROM WEB-VM")
	fmt.Println(msg)
	fmt.Println("===================================")
	*reply = "OK"
	return nil
}

func main() {
	err := rpc.RegisterName("AlertService", new(AlertService))
	if err != nil {
		panic(err)
	}

	listener, err := net.Listen("tcp", ":6666")
	if err != nil {
		panic(err)
	}
	defer listener.Close()

	fmt.Println("[Subscriber] Listening on :6666")

	for {
		conn, err := listener.Accept()
		if err != nil {
			continue
		}
		go rpc.ServeCodec(jsonrpc.NewServerCodec(conn))
	}
}
