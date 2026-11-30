package main

import (
	"context"
	"fmt"
	"os"

	"github.com/thekhanj/tci/internal/cli"
)

func main() {
	cmd := cli.NewCommand()
	if err := cmd.Run(context.Background(), os.Args); err != nil {
		fmt.Printf("err: %v\n", err)
	}
}
