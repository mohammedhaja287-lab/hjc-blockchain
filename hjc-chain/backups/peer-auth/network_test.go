//go:build ignore

package main

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/libp2p/go-libp2p/core/peer"
)

func TestNewHJCNode(t *testing.T) {
	node, err := newHJCNode()
	if err != nil {
		t.Fatalf("Failed to start HJC node: %v", err)
	}
	defer node.Close()

	if node.ID() == "" {
		t.Fatal("HJC peer ID is empty")
	}

	if len(node.Addrs()) == 0 {
		t.Fatal("HJC node has no listening addresses")
	}

	t.Log("HJC peer startup test passed")
}

func TestConnectHJCPeers(t *testing.T) {
	node1, err := newHJCNode()
	if err != nil {
		t.Fatalf("Failed to start peer 1: %v", err)
	}
	defer node1.Close()

	node2, err := newHJCNode()
	if err != nil {
		t.Fatalf("Failed to start peer 2: %v", err)
	}
	defer node2.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	err = node2.Connect(ctx, peer.AddrInfo{
		ID:    node1.ID(),
		Addrs: node1.Addrs(),
	})
	if err != nil {
		t.Fatalf("Peer 2 could not connect to peer 1: %v", err)
	}

	if node2.Network().Connectedness(node1.ID()).String() != "Connected" {
		t.Fatal("HJC peers are not connected")
	}

	t.Log("Two HJC peers connected successfully")
}

func TestHJCMessageExchange(t *testing.T) {
	node1, err := newHJCNode()
	if err != nil {
		t.Fatalf("Failed to start peer 1: %v", err)
	}
	defer node1.Close()

	node2, err := newHJCNode()
	if err != nil {
		t.Fatalf("Failed to start peer 2: %v", err)
	}
	defer node2.Close()

	received := make(chan string, 1)
	registerHJCMessageHandler(node2, received)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	err = node2.Connect(ctx, peer.AddrInfo{
		ID:    node1.ID(),
		Addrs: node1.Addrs(),
	})
	if err != nil {
		t.Fatalf("Peer connection failed: %v", err)
	}

	expected := "Hello from HJC Peer 1"

	err = sendHJCMessage(ctx, node1, node2.ID(), expected)
	if err != nil {
		t.Fatalf("Message sending failed: %v", err)
	}

	select {
	case message := <-received:
		if strings.TrimSpace(message) != expected {
			t.Fatalf("Expected %q, received %q", expected, message)
		}
		t.Log("HJC message received and verified successfully")
	case <-ctx.Done():
		t.Fatal("Timed out waiting for HJC message")
	}
}
