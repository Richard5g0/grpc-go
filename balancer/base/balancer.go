package base

import (
	"google.golang.org/grpc/balancer"
	"google.golang.org/grpc/connectivity"
)

func (b *baseBalancer) UpdateSubConnState(sc balancer.SubConn, state balancer.SubConnState) {
	b.mu.Lock()
	defer b.mu.Unlock()

	oldState, ok := b.subConns[sc]
	if !ok {
		return
	}

	b.subConns[sc] = state.ConnectivityState

	// Force picker regeneration if the state changed to or from READY
	if oldState != state.ConnectivityState {
		b.regeneratePicker()
	}
}

func (b *baseBalancer) regeneratePicker() {
	// Logic to filter out non-READY subchannels and update the ClientConn
	readySCs := make(map[balancer.SubConn]balancer.SubConnInfo)
	for sc, state := range b.subConns {
		if state == connectivity.Ready {
			readySCs[sc] = balancer.SubConnInfo{Address: sc.GetOrBuildAddress()}
		}
	}
	b.cc.UpdateState(balancer.State{ConnectivityState: connectivity.Ready, Picker: b.pickerBuilder.Build(base.PickerBuildInfo{ReadySCs: readySCs})})
}