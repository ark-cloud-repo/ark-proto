package arkv1_test

import (
	"context"
	"testing"

	"connectrpc.com/connect"
	arkv1 "github.com/ark-cloud-os/ark-proto/gen/go/ark/v1"
	"github.com/ark-cloud-os/ark-proto/gen/go/ark/v1/arkv1connect"
)

type mainNetworkStub struct{}

func (mainNetworkStub) ListVpcs(context.Context, *connect.Request[arkv1.ListVpcsRequest]) (*connect.Response[arkv1.ListVpcsResponse], error) {
	return nil, nil
}
func (mainNetworkStub) CreateVpc(context.Context, *connect.Request[arkv1.CreateVpcRequest]) (*connect.Response[arkv1.CreateVpcResponse], error) {
	return nil, nil
}
func (mainNetworkStub) DeleteVpc(context.Context, *connect.Request[arkv1.DeleteVpcRequest]) (*connect.Response[arkv1.DeleteVpcResponse], error) {
	return nil, nil
}
func (mainNetworkStub) ListSubnets(context.Context, *connect.Request[arkv1.ListSubnetsRequest]) (*connect.Response[arkv1.ListSubnetsResponse], error) {
	return nil, nil
}
func (mainNetworkStub) CreateSubnet(context.Context, *connect.Request[arkv1.CreateSubnetRequest]) (*connect.Response[arkv1.CreateSubnetResponse], error) {
	return nil, nil
}
func (mainNetworkStub) UpdateSubnet(context.Context, *connect.Request[arkv1.UpdateSubnetRequest]) (*connect.Response[arkv1.UpdateSubnetResponse], error) {
	return nil, nil
}
func (mainNetworkStub) DeleteSubnet(context.Context, *connect.Request[arkv1.DeleteSubnetRequest]) (*connect.Response[arkv1.DeleteSubnetResponse], error) {
	return nil, nil
}
func (mainNetworkStub) AttachFloatingIp(context.Context, *connect.Request[arkv1.AttachFloatingIpRequest]) (*connect.Response[arkv1.AttachFloatingIpResponse], error) {
	return nil, nil
}
func (mainNetworkStub) ReleaseFloatingIp(context.Context, *connect.Request[arkv1.ReleaseFloatingIpRequest]) (*connect.Response[arkv1.ReleaseFloatingIpResponse], error) {
	return nil, nil
}
func (mainNetworkStub) GetTopology(context.Context, *connect.Request[arkv1.GetTopologyRequest]) (*connect.Response[arkv1.GetTopologyResponse], error) {
	return nil, nil
}
func (mainNetworkStub) WatchTopology(context.Context, *connect.Request[arkv1.WatchTopologyRequest], *connect.ServerStream[arkv1.WatchTopologyResponse]) error {
	return nil
}

type mainActivityStub struct{}

func (mainActivityStub) ListActivities(context.Context, *connect.Request[arkv1.ListActivitiesRequest]) (*connect.Response[arkv1.ListActivitiesResponse], error) {
	return nil, nil
}
func (mainActivityStub) GetActivity(context.Context, *connect.Request[arkv1.GetActivityRequest]) (*connect.Response[arkv1.GetActivityResponse], error) {
	return nil, nil
}
func (mainActivityStub) SimulateRollback(context.Context, *connect.Request[arkv1.SimulateRollbackRequest]) (*connect.Response[arkv1.SimulateRollbackResponse], error) {
	return nil, nil
}
func (mainActivityStub) ExecuteRollback(context.Context, *connect.Request[arkv1.ExecuteRollbackRequest]) (*connect.Response[arkv1.ExecuteRollbackResponse], error) {
	return nil, nil
}
func (mainActivityStub) GetRevisionSnapshot(context.Context, *connect.Request[arkv1.GetRevisionSnapshotRequest]) (*connect.Response[arkv1.GetRevisionSnapshotResponse], error) {
	return nil, nil
}
func (mainActivityStub) WatchActivities(context.Context, *connect.Request[arkv1.WatchActivitiesRequest], *connect.ServerStream[arkv1.WatchActivitiesResponse]) error {
	return nil
}

type mainTransactionStub struct{}

func (mainTransactionStub) ValidateTransaction(context.Context, *connect.Request[arkv1.ValidateTransactionRequest]) (*connect.Response[arkv1.ValidateTransactionResponse], error) {
	return nil, nil
}
func (mainTransactionStub) CommitTransaction(context.Context, *connect.Request[arkv1.CommitTransactionRequest]) (*connect.Response[arkv1.CommitTransactionResponse], error) {
	return nil, nil
}

func TestAdditivePhase5ServicesAndMainCompatibility(t *testing.T) {
	var _ arkv1connect.NetworkServiceHandler = mainNetworkStub{}
	var _ arkv1connect.ActivityServiceHandler = mainActivityStub{}
	var _ arkv1connect.TransactionServiceHandler = mainTransactionStub{}

	wantProcedures := map[string]string{
		arkv1connect.NetworkDiagnosticsServiceTracePacketProcedure:        "/ark.v1.NetworkDiagnosticsService/TracePacket",
		arkv1connect.PatchBayServiceRewireWorkloadNicProcedure:            "/ark.v1.PatchBayService/RewireWorkloadNic",
		arkv1connect.TimeMachineServiceSimulateCherryPickRestoreProcedure: "/ark.v1.TimeMachineService/SimulateCherryPickRestore",
		arkv1connect.TimeMachineServiceExecuteCherryPickRestoreProcedure:  "/ark.v1.TimeMachineService/ExecuteCherryPickRestore",
		arkv1connect.IntentServiceCompileIntentProcedure:                  "/ark.v1.IntentService/CompileIntent",
	}
	for got, want := range wantProcedures {
		if got != want {
			t.Fatalf("procedure mismatch: got %q, want %q", got, want)
		}
	}
}

func TestPhase5GhostRevalidationAndPatchContractFields(t *testing.T) {
	valReq := &arkv1.ValidateTransactionRequest{
		Mode:         arkv1.TransactionMode_TRANSACTION_MODE_STAGED,
		GhostDraftId: "ghost-draft-1",
	}
	valResp := &arkv1.ValidateTransactionResponse{
		Valid:            true,
		HeadRevisionId:   "rev-head-1",
		OperationsDigest: "sha256:abc",
		GhostDraftId:     "ghost-draft-1",
	}
	op := &arkv1.TransactionOperation{
		OperationId:                "op-1",
		ExpectedResourceRevisionId: "rev-res-1",
		PartialNicRewire:           true,
		SourceGhostDraftId:         "ghost-draft-1",
		PatchUpdate:                true,
	}
	cpReq := &arkv1.ExecuteCherryPickRestoreRequest{
		TenantId:               "prod",
		SourceRevisionId:       "rev-src",
		ExpectedHeadRevisionId: "rev-head-1",
		ResourceKind:           "VIRTUAL_MACHINE",
		TargetName:             "web-01",
	}

	if valReq.GetGhostDraftId() != "ghost-draft-1" {
		t.Fatalf("unexpected ValidateTransactionRequest.GhostDraftId: %q", valReq.GetGhostDraftId())
	}
	if valResp.GetOperationsDigest() != "sha256:abc" || valResp.GetGhostDraftId() != "ghost-draft-1" {
		t.Fatalf("unexpected ValidateTransactionResponse ghost fields: %+v", valResp)
	}
	if op.GetExpectedResourceRevisionId() != "rev-res-1" || !op.GetPartialNicRewire() || op.GetSourceGhostDraftId() != "ghost-draft-1" || !op.GetPatchUpdate() {
		t.Fatalf("unexpected TransactionOperation Phase 5 fields: %+v", op)
	}
	if cpReq.GetExpectedHeadRevisionId() != "rev-head-1" {
		t.Fatalf("unexpected ExecuteCherryPickRestoreRequest.ExpectedHeadRevisionId: %q", cpReq.GetExpectedHeadRevisionId())
	}
}
