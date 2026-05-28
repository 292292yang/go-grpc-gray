package grpcgray

import (
	"math/rand/v2"
	"strconv"

	"google.golang.org/grpc/balancer"
	"google.golang.org/grpc/metadata"
)

type grayPicker struct {
	v1 []balancer.SubConn
	v2 []balancer.SubConn
}

func (p *grayPicker) Pick(info balancer.PickInfo) (balancer.PickResult, error) {
	ready := append([]balancer.SubConn{}, p.v1...)
	ready = append(ready, p.v2...)
	if len(ready) == 0 {
		return balancer.PickResult{}, balancer.ErrNoSubConnAvailable
	}
	uid := int64(0)
	if md, ok := metadata.FromOutgoingContext(info.Ctx); ok {
		if vals := md.Get("uid"); len(vals) > 0 {
			if id, err := strconv.ParseInt(vals[0], 10, 64); err == nil {
				uid = id
			}
		}
	}
	isGray := uid%10 < 8
	var sc balancer.SubConn
	if isGray && len(p.v2) > 0 {
		sc = p.v2[rand.IntN(len(p.v2))]
	} else if !isGray && len(p.v1) > 0 {
		sc = p.v1[rand.IntN(len(p.v1))]
	} else {
		// fallback: 没有选中的版本时随机选择任何 READY
		sc = ready[rand.IntN(len(ready))]
	}
	return balancer.PickResult{SubConn: sc}, nil
}
