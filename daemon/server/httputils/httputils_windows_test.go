//go:build windows

package httputils

import (
	"errors"
	"fmt"
	"net"
	"os"
	"testing"
	"time"

	"github.com/Microsoft/go-winio"
)

func TestCloseStreamsClosesNamedPipeHandle(t *testing.T) {
	pipeName := fmt.Sprintf(`\\.\pipe\moby-httputils-close-streams-%d`, os.Getpid())
	listener, err := winio.ListenPipe(pipeName, &winio.PipeConfig{MessageMode: true})
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	accepted := make(chan net.Conn, 1)
	acceptErr := make(chan error, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			acceptErr <- err
			return
		}
		accepted <- conn
	}()

	client, err := winio.DialPipe(pipeName, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	var server net.Conn
	select {
	case server = <-accepted:
	case err := <-acceptErr:
		t.Fatal(err)
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for named-pipe connection")
	}
	defer server.Close()

	// The exec route passes the hijacked connection as both input and output.
	// CloseWrite sends an EOF marker to the client, but leaves the server
	// handle open. CloseStreams must also close the handle itself.
	CloseStreams(server, server)

	if _, err := server.Read(make([]byte, 1)); !errors.Is(err, os.ErrClosed) {
		t.Fatalf("Read after CloseStreams = %v, want %v", err, os.ErrClosed)
	}
}
