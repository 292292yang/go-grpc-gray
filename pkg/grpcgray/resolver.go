package grpcgray

import (
	"fmt"

	"google.golang.org/grpc/resolver"
)

const Scheme = "gray"

func registerResolver() {
	fmt.Println("Registering resolver")
	resolver.Register(&builder{})
}

type builder struct{}

func (*builder) Scheme() string {
	return Scheme
}

func (*builder) Build(target resolver.Target,
	cc resolver.ClientConn,
	opts resolver.BuildOptions) (resolver.Resolver, error) {
	r := &grayResolver{
		target: target,
		cc:     cc,
	}
	r.start()
	return r, nil
}

type grayResolver struct {
	target resolver.Target
	cc     resolver.ClientConn
}

func (r *grayResolver) ResolveNow(o resolver.ResolveNowOptions) {
}

func (r *grayResolver) Close() {}

func (r *grayResolver) start() {
	addrs := []resolver.Address{
		{
			Addr: "127.0.0.1:9001",
		},
		{
			Addr: "127.0.0.1:9002",
		},
	}
	r.cc.UpdateState(resolver.State{
		Addresses: addrs,
	})
}
