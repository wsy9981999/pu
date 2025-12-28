package main

import (
	"PU/internal/cmd"

	"github.com/gogf/gf/v2/os/gcmd"
	"github.com/gogf/gf/v2/os/gctx"
)

func main() {
	ctx := gctx.GetInitCtx()
	object, err := gcmd.NewFromObject(cmd.Cmd)
	if err != nil {
		panic(err)
	}
	err = object.AddObject(cmd.String, cmd.Int)
	if err != nil {
		panic(err)

	}
	object.Run(ctx)
}
