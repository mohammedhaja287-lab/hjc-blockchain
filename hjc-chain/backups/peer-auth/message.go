//go:build ignore

package main

import (
	"bufio"
	"context"
	"fmt"
	"io"

	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/network"
	"github.com/libp2p/go-libp2p/core/peer"
)

const HJCProtocolID = "/hjc/message/1.0.0"

func registerHJCMessageHandler(node host.Host, received chan<- string) {
	node.SetStreamHandler(HJCProtocolID, func(stream network.Stream) {
		defer stream.Close()

		message, err := bufio.NewReader(stream).ReadString('\n')
		if err != nil && err != io.EOF {
			fmt.Println("HJC message read error:", err)
			return
		}

		if message != "" {
			received <- message
		}
	})
}

func sendHJCMessage(ctx context.Context, node host.Host, target peer.ID, message string) error {
	stream, err := node.NewStream(ctx, target, HJCProtocolID)
	if err != nil {
		return fmt.Errorf("failed to open HJC message stream: %w", err)
	}
	defer stream.Close()

	_, err = fmt.Fprintln(stream, message)
	if err != nil {
		return fmt.Errorf("failed to send HJC message: %w", err)
	}

	return nil
}
