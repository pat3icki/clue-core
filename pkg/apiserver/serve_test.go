package apiserver

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"

	"github.com/valyala/fasthttp"
	"github.com/valyala/fasthttp/fasthttputil"
)

func TestServeAndShutdown(t *testing.T) {
	srv := newTestServer(t, nil)
	srv.Get("/ping", func(c *Context) (Response, *Error) {
		return Response{Bytes: Bytes{ContentType: ContentTypeJSON, Data: []byte("\"pong\"\n")}}, ErrNone
	})

	ln := fasthttputil.NewInmemoryListener()
	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() { errCh <- srv.Serve(ctx, ln) }()

	client := &fasthttp.HostClient{
		Addr: "test.local",
		Dial: func(addr string) (net.Conn, error) { return ln.Dial() },
	}

	deadline := time.Now().Add(5 * time.Second)
	for {
		status, body, err := client.Get(nil, "http://test.local/ping")
		if err == nil {
			if status != fasthttp.StatusOK || string(body) != "\"pong\"\n" {
				t.Fatalf("ping = %d %q", status, body)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("server did not start: %v", err)
		}
		time.Sleep(5 * time.Millisecond)
	}

	cancel()
	select {
	case err := <-errCh:
		if err != nil {
			t.Fatalf("Serve: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Serve did not return after cancel")
	}
}

func TestServeTwice(t *testing.T) {
	srv := newTestServer(t, nil)
	srv.started.Store(true)

	if err := srv.Serve(context.Background(), fasthttputil.NewInmemoryListener()); !errors.Is(err, ErrServing) {
		t.Fatalf("err = %v, want ErrServing", err)
	}
}

func TestServeNilListener(t *testing.T) {
	srv := newTestServer(t, nil)
	if err := srv.Serve(context.Background(), nil); !errors.Is(err, ErrInvalidOptions) {
		t.Fatalf("err = %v, want ErrInvalidOptions", err)
	}
}
