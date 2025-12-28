package cmd

import (
	"bytes"
	"context"
	"math/rand/v2"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gtag"
)

var String = &sString{}

type sString struct {
	g.Meta `name:"string"`
}

func init() {
	gtag.Set("sym", "!\"#$%&'()*+,-./:;<=>?@[\\]^_`{|}~")
}

type sStringInput struct {
	g.Meta     `name:"string"`
	Count      int    `name:"count"  arg:"true" v:"required"`
	Pool       string `name:"pool" short:"p" description:"自定义字符串池"`
	Number     bool   `name:"number" short:"num" orphan:"true" description:"排除数字"`
	Alpha      bool   `name:"alpha" short:"a" orphan:"true" description:"排除字母"`
	UpperAlpha bool   `name:"upperAlpha" short:"u" orphan:"true" description:"排除大写字母"`
	LowerAlpha bool   `name:"lowerAlpha" short:"l" orphan:"true" description:"排除小写字母"`
	Symbol     bool   `name:"symbol" short:"s" orphan:"true" description:"排除{sym}"`
	Custom     string `name:"custom" short:"c" orphan:"true" description:"自定义排除字符"`
}

type sStringOutput struct {
}

func (receiver *sString) Index(ctx context.Context, in sStringInput) (out *sStringOutput, err error) {

	if in.Count < 0 {
		return nil, gerror.NewCodef(gcode.CodeInvalidParameter, "The Count value `%d` must be greater than or equal to 0", in.Count)
	}
	pool := ""

	if len(in.Pool) == 0 {
		if !in.Number {
			pool += "0123456789"
		}
		if !in.UpperAlpha && !in.Alpha {
			pool += "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
		}
		if !in.LowerAlpha && !in.Alpha {
			pool += "abcdefghijklmnopqrstuvwxyz"
		}
		if !in.Symbol {
			pool += "!\"#$%&'()*+,-./:;<=>?@[\\]^_`{|}~"
		}

		if in.Custom != "" {
			// 如果提供了自定义字符集，则从默认池中移除自定义字符集中的字符
			for _, customChar := range in.Custom {
				pool = gstr.Replace(pool, string(customChar), "")
			}
		}

	} else {
		pool = in.Pool
	}
	if len(pool) == 0 {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "Character pool cannot be empty")
	}

	r := rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	buffer := bytes.NewBuffer(make([]byte, in.Count))
	for range in.Count {
		n := r.IntN(len(pool))
		buffer.WriteByte(pool[n])
	}
	g.Log().Print(ctx, buffer.String())
	return
}
