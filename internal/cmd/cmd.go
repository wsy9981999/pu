package cmd

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcmd"
)

var Cmd = &sCmd{}

type sCmd struct {
	g.Meta `name:"pu"`
}

type sCmdInput struct {
	g.Meta `name:"pu"`
}

type sCmdOutput struct {
}

func (receiver *sCmd) Index(ctx context.Context, in sCmdInput) (out *sCmdOutput, err error) {

	gcmd.CommandFromCtx(ctx).Print()
	return
}
