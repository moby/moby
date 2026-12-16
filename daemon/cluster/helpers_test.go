package cluster

import (
	"context"
	"testing"

	cerrdefs "github.com/containerd/errdefs"
	swarmapi "github.com/moby/swarmkit/v2/api"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gotest.tools/v3/assert"
	is "gotest.tools/v3/assert/cmp"
)

type fakeNetworkLister struct {
	swarmapi.ControlClient

	networks []*swarmapi.Network
}

func (f *fakeNetworkLister) GetNetwork(_ context.Context, req *swarmapi.GetNetworkRequest, _ ...grpc.CallOption) (*swarmapi.GetNetworkResponse, error) {
	for _, n := range f.networks {
		if n.ID == req.NetworkID {
			return &swarmapi.GetNetworkResponse{Network: n}, nil
		}
	}
	return nil, status.Errorf(codes.NotFound, "network %s not found", req.NetworkID)
}

func (f *fakeNetworkLister) ListNetworks(_ context.Context, req *swarmapi.ListNetworksRequest, _ ...grpc.CallOption) (*swarmapi.ListNetworksResponse, error) {
	var found []*swarmapi.Network
	for _, n := range f.networks {
		for _, name := range req.Filters.Names {
			if n.Spec.Annotations.Name == name {
				found = append(found, n)
			}
		}
		for _, prefix := range req.Filters.IDPrefixes {
			if len(prefix) <= len(n.ID) && n.ID[:len(prefix)] == prefix {
				found = append(found, n)
			}
		}
	}
	return &swarmapi.ListNetworksResponse{Networks: found}, nil
}

func TestGetNetwork(t *testing.T) {
	ingress := &swarmapi.Network{ID: "ingressid", Spec: swarmapi.NetworkSpec{Annotations: swarmapi.Annotations{Name: "ingress"}}}
	internal := &swarmapi.Network{ID: "internalid", Spec: swarmapi.NetworkSpec{Annotations: swarmapi.Annotations{Name: "internal"}}}
	client := &fakeNetworkLister{networks: []*swarmapi.Network{ingress, internal}}

	for _, input := range []string{"ingressid", "ingress", "ingr"} {
		n, err := getNetwork(t.Context(), client, input, nil)
		assert.NilError(t, err, input)
		assert.Check(t, is.Equal(n.ID, "ingressid"), input)
	}

	_, err := getNetwork(t.Context(), client, "missing", nil)
	assert.Check(t, is.ErrorType(err, cerrdefs.IsNotFound))
	assert.Check(t, is.Error(err, "network missing not found"))

	_, err = getNetwork(t.Context(), client, "in", nil)
	assert.Check(t, is.ErrorType(err, cerrdefs.IsInvalidArgument))
}
