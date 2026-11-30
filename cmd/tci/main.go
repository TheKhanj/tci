package main

import (
	"context"
	"fmt"
	"os"

	"github.com/thekhanj/tci/internal/command"
)

func main() {
	cmd := command.NewCommand()
	if err := cmd.Run(context.Background(), os.Args); err != nil {
		fmt.Printf("err: %v\n", err)
	}
}
