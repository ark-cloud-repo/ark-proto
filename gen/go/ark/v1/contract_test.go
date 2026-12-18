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

type mainStorageStub struct{}

func (mainStorageStub) ListStoragePools(context.Context, *connect.Request[arkv1.ListStoragePoolsRequest]) (*connect.Response[arkv1.ListStoragePoolsResponse], error) {
	return nil, nil
}
func (mainStorageStub) ListVolumes(context.Context, *connect.Request[arkv1.ListVolumesRequest]) (*connect.Response[arkv1.ListVolumesResponse], error) {
	return nil, nil
}
func (mainStorageStub) CreateVolume(context.Context, *connect.Request[arkv1.CreateVolumeRequest]) (*connect.Response[arkv1.CreateVolumeResponse], error) {
	return nil, nil
}
func (mainStorageStub) ResizeVolume(context.Context, *connect.Request[arkv1.ResizeVolumeRequest]) (*connect.Response[arkv1.ResizeVolumeResponse], error) {
	return nil, nil
}
func (mainStorageStub) DeleteVolume(context.Context, *connect.Request[arkv1.DeleteVolumeRequest]) (*connect.Response[arkv1.DeleteVolumeResponse], error) {
	return nil, nil
}
func (mainStorageStub) CreateSnapshot(context.Context, *connect.Request[arkv1.CreateSnapshotRequest]) (*connect.Response[arkv1.CreateSnapshotResponse], error) {
	return nil, nil
}
func (mainStorageStub) WatchStorage(context.Context, *connect.Request[arkv1.WatchStorageRequest], *connect.ServerStream[arkv1.WatchStorageResponse]) error {
	return nil
}

type mainWorkloadStub struct{}

func (mainWorkloadStub) ListWorkloads(context.Context, *connect.Request[arkv1.ListWorkloadsRequest]) (*connect.Response[arkv1.ListWorkloadsResponse], error) {
	return nil, nil
}
func (mainWorkloadStub) GetWorkload(context.Context, *connect.Request[arkv1.GetWorkloadRequest]) (*connect.Response[arkv1.GetWorkloadResponse], error) {
	return nil, nil
}
func (mainWorkloadStub) CreateWorkload(context.Context, *connect.Request[arkv1.CreateWorkloadRequest]) (*connect.Response[arkv1.CreateWorkloadResponse], error) {
	return nil, nil
}
func (mainWorkloadStub) UpdateWorkload(context.Context, *connect.Request[arkv1.UpdateWorkloadRequest]) (*connect.Response[arkv1.UpdateWorkloadResponse], error) {
	return nil, nil
}
func (mainWorkloadStub) DeleteWorkload(context.Context, *connect.Request[arkv1.DeleteWorkloadRequest]) (*connect.Response[arkv1.DeleteWorkloadResponse], error) {
	return nil, nil
}
func (mainWorkloadStub) PowerActionWorkload(context.Context, *connect.Request[arkv1.PowerActionWorkloadRequest]) (*connect.Response[arkv1.PowerActionWorkloadResponse], error) {
	return nil, nil
}
func (mainWorkloadStub) LiveMigrateWorkload(context.Context, *connect.Request[arkv1.LiveMigrateWorkloadRequest]) (*connect.Response[arkv1.LiveMigrateWorkloadResponse], error) {
	return nil, nil
}
func (mainWorkloadStub) OpenConsoleTicket(context.Context, *connect.Request[arkv1.OpenConsoleTicketRequest]) (*connect.Response[arkv1.OpenConsoleTicketResponse], error) {
	return nil, nil
}
func (mainWorkloadStub) WatchWorkloads(context.Context, *connect.Request[arkv1.WatchWorkloadsRequest], *connect.ServerStream[arkv1.WatchWorkloadsResponse]) error {
	return nil
}

func TestAdditivePhase6ImageAndStorageAdminContracts(t *testing.T) {
	var _ arkv1connect.StorageServiceHandler = mainStorageStub{}
	var _ arkv1connect.WorkloadServiceHandler = mainWorkloadStub{}

	wantProcedures := map[string]string{
		arkv1connect.ImageServiceListImagesProcedure:                      "/ark.v1.ImageService/ListImages",
		arkv1connect.ImageServiceCreateImageFromUrlProcedure:              "/ark.v1.ImageService/CreateImageFromUrl",
		arkv1connect.ImageServiceInitImageUploadProcedure:                 "/ark.v1.ImageService/InitImageUpload",
		arkv1connect.ImageServiceRegisterOciImageProcedure:                "/ark.v1.ImageService/RegisterOciImage",
		arkv1connect.ImageServiceDeleteImageProcedure:                     "/ark.v1.ImageService/DeleteImage",
		arkv1connect.ImageServiceWatchImagesProcedure:                     "/ark.v1.ImageService/WatchImages",
		arkv1connect.StorageAdminServiceListStorageBackendsProcedure:      "/ark.v1.StorageAdminService/ListStorageBackends",
		arkv1connect.StorageAdminServiceSetStorageBackendEnabledProcedure: "/ark.v1.StorageAdminService/SetStorageBackendEnabled",
		arkv1connect.StorageAdminServiceCreateStoragePoolProcedure:        "/ark.v1.StorageAdminService/CreateStoragePool",
		arkv1connect.StorageAdminServiceUpdateStoragePoolProcedure:        "/ark.v1.StorageAdminService/UpdateStoragePool",
		arkv1connect.StorageAdminServiceDeleteStoragePoolProcedure:        "/ark.v1.StorageAdminService/DeleteStoragePool",
		arkv1connect.StorageAdminServiceSetDefaultStoragePoolProcedure:    "/ark.v1.StorageAdminService/SetDefaultStoragePool",
		arkv1connect.StorageAdminServiceWatchStorageBackendsProcedure:     "/ark.v1.StorageAdminService/WatchStorageBackends",
		arkv1connect.StorageAdminServiceListNodeDisksProcedure:            "/ark.v1.StorageAdminService/ListNodeDisks",
		arkv1connect.StorageAdminServiceProvisionNodeDiskProcedure:        "/ark.v1.StorageAdminService/ProvisionNodeDisk",
	}
	for got, want := range wantProcedures {
		if got != want {
			t.Fatalf("procedure mismatch: got %q, want %q", got, want)
		}
	}

	wlSpec := &arkv1.WorkloadSpec{
		Vcpu:            2,
		MemoryMib:       2048,
		ImageId:         "img-ubuntu-2404",
		BootDiskGib:     20,
		BootStoragePool: "nfs-nas",
		CloudInit: &arkv1.CloudInitConfig{
			Username:          "ubuntu",
			Password:          "secret-input",
			SshAuthorizedKeys: []string{"ssh-ed25519 AAAA"},
			SecretName:        "vm-01-cloudinit",
		},
	}
	if wlSpec.GetImageId() != "img-ubuntu-2404" || wlSpec.GetBootDiskGib() != 20 || wlSpec.GetBootStoragePool() != "nfs-nas" {
		t.Fatalf("unexpected WorkloadSpec Phase 6 fields: %+v", wlSpec)
	}
	if wlSpec.GetCloudInit().GetUsername() != "ubuntu" || wlSpec.GetCloudInit().GetSecretName() != "vm-01-cloudinit" {
		t.Fatalf("unexpected CloudInitConfig fields: %+v", wlSpec.GetCloudInit())
	}

	pool := &arkv1.StoragePool{
		Name:              "nfs-nas",
		CsiDriver:         "nfs.csi.k8s.io",
		SupportsRwx:       true,
		DefaultPool:       false,
		BackendId:         "csi-driver-nfs",
		BoundPvcCount:     3,
		ReclaimPolicy:     "Delete",
		VolumeBindingMode: "Immediate",
		Parameters:        map[string]string{"server": "192.168.100.50", "share": "/mnt/tank/k8s"},
	}
	if pool.GetBackendId() != "csi-driver-nfs" || pool.GetBoundPvcCount() != 3 || pool.GetParameters()["server"] != "192.168.100.50" {
		t.Fatalf("unexpected StoragePool Phase 6 fields: %+v", pool)
	}

	wantActions := []arkv1.ActionType{
		arkv1.ActionType_ACTION_TYPE_CREATE_IMAGE,
		arkv1.ActionType_ACTION_TYPE_DELETE_IMAGE,
		arkv1.ActionType_ACTION_TYPE_ENABLE_STORAGE_BACKEND,
		arkv1.ActionType_ACTION_TYPE_DISABLE_STORAGE_BACKEND,
		arkv1.ActionType_ACTION_TYPE_CREATE_STORAGE_POOL,
		arkv1.ActionType_ACTION_TYPE_UPDATE_STORAGE_POOL,
		arkv1.ActionType_ACTION_TYPE_DELETE_STORAGE_POOL,
		arkv1.ActionType_ACTION_TYPE_SET_DEFAULT_STORAGE_POOL,
		arkv1.ActionType_ACTION_TYPE_PROVISION_NODE_DISK,
	}
	for i, a := range wantActions {
		if int32(a) != int32(21+i) {
			t.Fatalf("unexpected ActionType enum value for %v: got %d, want %d", a, a, 21+i)
		}
	}
}
