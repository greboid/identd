package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/csmith/envflag/v2"
	"github.com/csmith/slogflags"
)

var (
	response = flag.String("response", "ident", "Response to ident request")
	port     = flag.Int("port", 8000, "Port to listen on")
)

func main() {
	envflag.Parse()
	slogflags.Logger(slogflags.WithSetDefault(true))
	sigWait := make(chan os.Signal, 1)
	signal.Notify(sigWait, os.Interrupt, syscall.SIGTERM, syscall.SIGQUIT)
	done := make(chan bool, 1)
	go func() {
		<-sigWait
		done <- true
	}()

	slog.Info("Starting identd", "port", *port)
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", *port))
	if err != nil {
		slog.Error("Unable to listen", "error", err)
		return
	}
	go handleConnections(listener)
	<-done
	_ = listener.Close()
	slog.Info("Exiting")
}

func handleConnections(listener net.Listener) {
	for {
		c, err := listener.Accept()
		if errors.Is(err, net.ErrClosed) {
			break
		}
		if err != nil {
			slog.Error("Unable to accept connection", "error", err)
			break
		}
		go handleConnection(c)
	}
}

func handleConnection(c net.Conn) {
	line, _, _ := bufio.NewReader(c).ReadLine()
	data := strings.Split(strings.ReplaceAll(string(line), " ", ""), ",")
	if len(data) != 2 {
		_ = c.Close()
		return
	}
	_, _ = c.Write([]byte(fmt.Sprintf("%s, %s : USERID : UNIX : %s\r\n", strings.TrimSpace(data[0]), strings.TrimSpace(data[1]), *response)))
	_ = c.Close()
}
