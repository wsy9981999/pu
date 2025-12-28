package cmd

import (
	"context"
	"fmt"
	"math"
	"math/rand/v2"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/gogf/gf/v2/util/gtag"
)

var Int = sInt{}

type sInt struct {
	g.Meta `name:"int"`
}

func init() {
	gtag.Sets(g.MapStrStr{
		"Max": gconv.String(math.MaxInt64 - 1),
	})

}

type sIntInput struct {
	g.Meta `name:"int"`
	Max    int64 `name:"max" short:"M" description:"生成最大值" d:"{Max}"`
	Min    int64 `name:"min" short:"m"  description:"生成最小值" d:"0"`
}
type sIntOutput struct {
}

func (receiver sInt) Index(ctx context.Context, in sIntInput) (out *sIntOutput, err error) {
	if in.Min > in.Max {
		panic("randomIntInRange: a > b")
	}
	r := rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	n := in.Max - in.Min + 1
	if n <= 0 {
		panic("randomIntInRange: range too large (integer overflow)")
	}
	fmt.Println(in.Min + r.Int64N(n))

	return

}
