package redismock

import (
	"testing"

	"go.uber.org/goleak"
)

func TestCloseClientMock(t *testing.T) {
	defer goleak.VerifyNone(t)

	client, mock := NewClientMock()

	// Use the client
	mock.ExpectPing().SetVal("PONG")
	if err := client.Ping(ctx).Err(); err != nil {
		t.Fatal(err)
	}

	// Close the mock (this should close both internal clients)
	if err := mock.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestCloseClusterMock(t *testing.T) {
	defer goleak.VerifyNone(t)

	client, mock := NewClusterMock()

	// Use the client
	mock.ExpectPing().SetVal("PONG")
	if err := client.Ping(ctx).Err(); err != nil {
		t.Fatal(err)
	}

	// Close the mock (this should close both internal clients)
	if err := mock.Close(); err != nil {
		t.Fatal(err)
	}
}
