package main

import (
	"os"

	"github.com/cosmos/cosmos-sdk/server/cmd"
	hjccmd "github.com/mohammedhaja287-lab/hjc-chain/cmd/hjcd/command"
)

func main() {
	if err := cmd.Execute(hjccmd.NewRootCmd(), "HJC", hjccmd.DefaultNodeHome); err != nil {
		os.Exit(1)
	}
}
