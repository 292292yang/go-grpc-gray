package grpcgray

import (
	"fmt"
	"strings"

	"google.golang.org/grpc/balancer"
	"google.golang.org/grpc/balancer/base"
)

const Name = "gray_balancer"

func registerBalancer() {
	fmt.Println("Registering balancer")
	balancer.Register(
		base.NewBalancerBuilder(
			Name,
			&pickerBuilder{},
			base.Config{},
		),
	)
}

type pickerBuilder struct{}

func (*pickerBuilder) Build(info base.PickerBuildInfo) balancer.Picker {
	p := &grayPicker{}
	for sc, scInfo := range info.ReadySCs {
		addr := scInfo.Address.Addr
		if strings.Contains(addr, "9001") {
			p.v1 = append(p.v1, sc)
		} else if strings.Contains(addr, "9002") {
			p.v2 = append(p.v2, sc)
		}
	}
	return p
}
