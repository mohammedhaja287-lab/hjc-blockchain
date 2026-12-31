package main

import (
	"fmt"

	libp2p "github.com/libp2p/go-libp2p"
	"github.com/libp2p/go-libp2p/core/host"
)

func newHJCNode() (host.Host, error) {
	node, err := libp2p.New(
		libp2p.ListenAddrStrings("/ip4/0.0.0.0/tcp/0"),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to start HJC node: %w", err)
	}

	fmt.Println("HJC peer node started")
	fmt.Println("Peer ID:", node.ID())

	for _, addr := range node.Addrs() {
		fmt.Println("Listening address:", addr)
	}

	return node, nil
}
