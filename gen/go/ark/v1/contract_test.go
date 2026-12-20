package arkv1_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"connectrpc.com/connect"
	arkv1 "github.com/ark-cloud-os/ark-proto/gen/go/ark/v1"
	"github.com/ark-cloud-os/ark-proto/gen/go/ark/v1/arkv1connect"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/known/timestamppb"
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
		arkv1connect.ImageServiceUploadImageChunkProcedure:                "/ark.v1.ImageService/UploadImageChunk",
		arkv1connect.ImageServiceCompleteImageUploadProcedure:             "/ark.v1.ImageService/CompleteImageUpload",
		arkv1connect.ImageServiceAbortImageUploadProcedure:                "/ark.v1.ImageService/AbortImageUpload",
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
		arkv1connect.StorageAdminServiceWatchNodeDisksProcedure:           "/ark.v1.StorageAdminService/WatchNodeDisks",
		arkv1connect.StorageAdminServiceProvisionNodeDiskProcedure:        "/ark.v1.StorageAdminService/ProvisionNodeDisk",
		arkv1connect.NodeDiskProbeServiceReportNodeDisksProcedure:         "/ark.v1.NodeDiskProbeService/ReportNodeDisks",
		arkv1connect.NodeDiskProbeServiceProbeNodeDisksProcedure:          "/ark.v1.NodeDiskProbeService/ProbeNodeDisks",
	}
	for got, want := range wantProcedures {
		if got != want {
			t.Fatalf("procedure mismatch: got %q, want %q", got, want)
		}
	}

	initUploadDesc := (&arkv1.InitImageUploadResponse{}).ProtoReflect().Descriptor()
	if !initUploadDesc.ReservedRanges().Has(2) || !initUploadDesc.ReservedNames().Has("upload_path") {
		t.Fatalf("expected InitImageUploadResponse to reserve field 2 and name upload_path")
	}
	initUploadResp := &arkv1.InitImageUploadResponse{
		UploadSessionToken: "sess-1",
		MaxUploadBytes:     32 << 30,
		MaxChunkBytes:      4 << 20,
	}
	if initUploadResp.GetMaxChunkBytes() != 4<<20 {
		t.Fatalf("unexpected MaxChunkBytes: %d", initUploadResp.GetMaxChunkBytes())
	}

	chunkReq := &arkv1.UploadImageChunkRequest{
		ImageId:            "img-1",
		UploadSessionToken: "sess-1",
		SequenceNumber:     0,
		ByteOffset:         0,
		Data:               []byte("QFI\xfb"),
	}
	completeReq := &arkv1.CompleteImageUploadRequest{
		ImageId:            "img-1",
		UploadSessionToken: "sess-1",
		TotalChunks:        1,
		TotalBytes:         4,
		Sha256Checksum:     "sha256:abc",
	}
	abortReq := &arkv1.AbortImageUploadRequest{
		ImageId:            "img-1",
		UploadSessionToken: "sess-1",
		Reason:             "cancelled",
	}
	if chunkReq.GetImageId() != "img-1" || completeReq.GetTotalChunks() != 1 || abortReq.GetReason() != "cancelled" {
		t.Fatalf("unexpected chunked upload contract fields")
	}

	delPoolDesc := (&arkv1.DeleteStoragePoolRequest{}).ProtoReflect().Descriptor()
	if !delPoolDesc.ReservedRanges().Has(2) || !delPoolDesc.ReservedNames().Has("force") {
		t.Fatalf("expected DeleteStoragePoolRequest to reserve field 2 and name force")
	}

	diskWatch := &arkv1.WatchNodeDisksResponse{
		EventType: arkv1.WatchEventType_WATCH_EVENT_TYPE_UPSERT,
		NodeName:  "ark-lab-01",
		StableId:  "wwn-0x5000",
		Disk: &arkv1.NodeDisk{
			NodeName:         "ark-lab-01",
			DevPath:          "/dev/sdb",
			StableId:         "wwn-0x5000",
			BusPath:          "/pci0000:00/virtio2",
			ObservedAt:       timestamppb.Now(),
			ReportGeneration: 7,
		},
	}
	provReq := &arkv1.ProvisionNodeDiskRequest{
		NodeName:          "ark-lab-01",
		DevPath:           "/dev/sdb",
		StableId:          "wwn-0x5000",
		Target:            arkv1.HciProvisionTarget_HCI_PROVISION_TARGET_LONGHORN,
		ExpectedSizeBytes: 20 << 30,
	}
	if diskWatch.GetDisk().GetBusPath() == "" || diskWatch.GetDisk().GetObservedAt() == nil || diskWatch.GetDisk().GetReportGeneration() != 7 {
		t.Fatalf("unexpected NodeDisk metadata: %+v", diskWatch.GetDisk())
	}
	if provReq.GetStableId() != "wwn-0x5000" || provReq.GetExpectedSizeBytes() != 20<<30 {
		t.Fatalf("unexpected ProvisionNodeDiskRequest fields: %+v", provReq)
	}

	wlSpec := &arkv1.WorkloadSpec{
		Vcpu:            2,
		MemoryMib:       2048,
		ImageId:         "img-ubuntu-2404",
		BootDiskGib:     20,
		BootStoragePool: "nfs-nas",
		CloudInit: &arkv1.CloudInitReference{
			Username:           "ubuntu",
			SshAuthorizedKeys:  []string{"ssh-ed25519 AAAA"},
			SecretName:         "vm-01-cloudinit-v1",
			PasswordConfigured: true,
		},
	}
	createWlReq := &arkv1.CreateWorkloadRequest{
		TenantId: "prod-core",
		Name:     "vm-01",
		Kind:     arkv1.WorkloadKind_WORKLOAD_KIND_VM,
		Spec:     wlSpec,
		CloudInitInput: &arkv1.CloudInitInput{
			Username:          "ubuntu",
			Password:          "secret-input",
			SshAuthorizedKeys: []string{"ssh-ed25519 AAAA"},
		},
	}
	updateWlReq := &arkv1.UpdateWorkloadRequest{
		TenantId: "prod-core",
		Id:       "vm-01",
		Spec:     wlSpec,
		CloudInitInput: &arkv1.CloudInitInput{
			Username: "ubuntu",
			Password: "secret-rotated",
		},
	}
	if wlSpec.GetImageId() != "img-ubuntu-2404" || wlSpec.GetBootDiskGib() != 20 || wlSpec.GetBootStoragePool() != "nfs-nas" {
		t.Fatalf("unexpected WorkloadSpec Phase 6 fields: %+v", wlSpec)
	}
	if wlSpec.GetCloudInit().GetUsername() != "ubuntu" || wlSpec.GetCloudInit().GetSecretName() != "vm-01-cloudinit-v1" || !wlSpec.GetCloudInit().GetPasswordConfigured() {
		t.Fatalf("unexpected CloudInitReference fields: %+v", wlSpec.GetCloudInit())
	}
	if createWlReq.GetCloudInitInput().GetPassword() != "secret-input" || updateWlReq.GetCloudInitInput().GetPassword() != "secret-rotated" {
		t.Fatalf("unexpected CloudInitInput on workload requests")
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
		Draining:          true,
	}
	if pool.GetBackendId() != "csi-driver-nfs" || pool.GetBoundPvcCount() != 3 || pool.GetParameters()["server"] != "192.168.100.50" || !pool.GetDraining() {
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

func assertNoSecretFieldsReachable(t *testing.T, root protoreflect.MessageDescriptor) {
	t.Helper()
	visited := make(map[protoreflect.FullName]bool)
	var walk func(md protoreflect.MessageDescriptor, path string)
	walk = func(md protoreflect.MessageDescriptor, path string) {
		full := md.FullName()
		if full == "ark.v1.CloudInitInput" || full == "ark.v1.IscsiPoolConfig" {
			t.Fatalf("forbidden secret input type %s reachable at %s", full, path)
		}
		if visited[full] {
			return
		}
		visited[full] = true
		fields := md.Fields()
		for i := 0; i < fields.Len(); i++ {
			fd := fields.Get(i)
			name := string(fd.Name())
			fieldPath := path + "." + name
			if strings.Contains(name, "password") && name != "password_configured" {
				t.Fatalf("forbidden password field %q reachable at %s", name, fieldPath)
			}
			if strings.Contains(name, "driver_config_yaml") {
				t.Fatalf("forbidden secret config field %q reachable at %s", name, fieldPath)
			}
			if fd.Kind() == protoreflect.MessageKind {
				walk(fd.Message(), fieldPath)
			}
		}
	}
	walk(root, string(root.FullName()))
}

func TestNoPasswordOrSecretInputInReadAndWatchResponses(t *testing.T) {
	descriptors := []protoreflect.MessageDescriptor{
		(&arkv1.Workload{}).ProtoReflect().Descriptor(),
		(&arkv1.WorkloadSpec{}).ProtoReflect().Descriptor(),
		(&arkv1.ListWorkloadsResponse{}).ProtoReflect().Descriptor(),
		(&arkv1.GetWorkloadResponse{}).ProtoReflect().Descriptor(),
		(&arkv1.CreateWorkloadResponse{}).ProtoReflect().Descriptor(),
		(&arkv1.UpdateWorkloadResponse{}).ProtoReflect().Descriptor(),
		(&arkv1.PowerActionWorkloadResponse{}).ProtoReflect().Descriptor(),
		(&arkv1.LiveMigrateWorkloadResponse{}).ProtoReflect().Descriptor(),
		(&arkv1.WatchWorkloadsResponse{}).ProtoReflect().Descriptor(),
		(&arkv1.StoragePool{}).ProtoReflect().Descriptor(),
		(&arkv1.StorageBackend{}).ProtoReflect().Descriptor(),
		(&arkv1.ListStoragePoolsResponse{}).ProtoReflect().Descriptor(),
		(&arkv1.ListStorageBackendsResponse{}).ProtoReflect().Descriptor(),
		(&arkv1.CreateStoragePoolResponse{}).ProtoReflect().Descriptor(),
		(&arkv1.UpdateStoragePoolResponse{}).ProtoReflect().Descriptor(),
		(&arkv1.SetDefaultStoragePoolResponse{}).ProtoReflect().Descriptor(),
		(&arkv1.WatchStorageBackendsResponse{}).ProtoReflect().Descriptor(),
		(&arkv1.WatchNodeDisksResponse{}).ProtoReflect().Descriptor(),
		(&arkv1.CatalogImage{}).ProtoReflect().Descriptor(),
		(&arkv1.ListImagesResponse{}).ProtoReflect().Descriptor(),
		(&arkv1.WatchImagesResponse{}).ProtoReflect().Descriptor(),
	}
	for _, md := range descriptors {
		assertNoSecretFieldsReachable(t, md)
	}
}

type mainPluginStub struct{}

func (mainPluginStub) ListPlugins(context.Context, *connect.Request[arkv1.ListPluginsRequest]) (*connect.Response[arkv1.ListPluginsResponse], error) {
	return nil, nil
}
func (mainPluginStub) GetPlugin(context.Context, *connect.Request[arkv1.GetPluginRequest]) (*connect.Response[arkv1.GetPluginResponse], error) {
	return nil, nil
}
func (mainPluginStub) EnablePlugin(context.Context, *connect.Request[arkv1.EnablePluginRequest]) (*connect.Response[arkv1.EnablePluginResponse], error) {
	return nil, nil
}
func (mainPluginStub) DisablePlugin(context.Context, *connect.Request[arkv1.DisablePluginRequest]) (*connect.Response[arkv1.DisablePluginResponse], error) {
	return nil, nil
}
func (mainPluginStub) WatchPlugins(context.Context, *connect.Request[arkv1.WatchPluginsRequest], *connect.ServerStream[arkv1.WatchPluginsResponse]) error {
	return nil
}

func TestAdditivePhase7PluginAndMigrationContracts(t *testing.T) {
	var _ arkv1connect.PluginServiceHandler = mainPluginStub{}

	wantProcedures := map[string]string{
		arkv1connect.PluginConfigServiceUpdatePluginConfigProcedure:   "/ark.v1.PluginConfigService/UpdatePluginConfig",
		arkv1connect.DnsDhcpServiceGetDnsDhcpStatusProcedure:          "/ark.v1.DnsDhcpService/GetDnsDhcpStatus",
		arkv1connect.DnsDhcpServicePreviewDnsDhcpSyncProcedure:        "/ark.v1.DnsDhcpService/PreviewDnsDhcpSync",
		arkv1connect.DnsDhcpServiceTriggerDnsDhcpSyncProcedure:        "/ark.v1.DnsDhcpService/TriggerDnsDhcpSync",
		arkv1connect.FaasServiceListFaasFunctionsProcedure:            "/ark.v1.FaasService/ListFaasFunctions",
		arkv1connect.FaasServiceGetFaasFunctionProcedure:              "/ark.v1.FaasService/GetFaasFunction",
		arkv1connect.FaasServiceCreateFaasFunctionProcedure:           "/ark.v1.FaasService/CreateFaasFunction",
		arkv1connect.FaasServiceUpdateFaasFunctionProcedure:           "/ark.v1.FaasService/UpdateFaasFunction",
		arkv1connect.FaasServiceDeleteFaasFunctionProcedure:           "/ark.v1.FaasService/DeleteFaasFunction",
		arkv1connect.FaasServiceInvokeFaasFunctionProcedure:           "/ark.v1.FaasService/InvokeFaasFunction",
		arkv1connect.FaasServiceWatchFaasFunctionsProcedure:           "/ark.v1.FaasService/WatchFaasFunctions",
		arkv1connect.MigrationServiceDiscoverSourceVmsProcedure:       "/ark.v1.MigrationService/DiscoverSourceVms",
		arkv1connect.MigrationServiceStartMigrationProcedure:          "/ark.v1.MigrationService/StartMigration",
		arkv1connect.MigrationServiceListMigrationsProcedure:          "/ark.v1.MigrationService/ListMigrations",
		arkv1connect.MigrationServiceGetMigrationProcedure:            "/ark.v1.MigrationService/GetMigration",
		arkv1connect.MigrationServiceAdvanceMigrationCutoverProcedure: "/ark.v1.MigrationService/AdvanceMigrationCutover",
		arkv1connect.MigrationServiceRollbackMigrationProcedure:       "/ark.v1.MigrationService/RollbackMigration",
		arkv1connect.MigrationServiceWatchMigrationsProcedure:         "/ark.v1.MigrationService/WatchMigrations",
	}
	for got, want := range wantProcedures {
		if got != want {
			t.Fatalf("procedure mismatch: got %q, want %q", got, want)
		}
	}

	secretStatusDesc := (&arkv1.PluginSecretKeyStatus{}).ProtoReflect().Descriptor()
	wantFields := []string{"key", "configured", "required", "description", "updated_at"}
	if secretStatusDesc.Fields().Len() != len(wantFields) {
		t.Fatalf("PluginSecretKeyStatus field count mismatch: got %d, want %d", secretStatusDesc.Fields().Len(), len(wantFields))
	}
	for i, want := range wantFields {
		got := string(secretStatusDesc.Fields().Get(i).Name())
		if got != want {
			t.Fatalf("PluginSecretKeyStatus field %d mismatch: got %q, want %q", i, got, want)
		}
	}

	wantActions := map[arkv1.ActionType]int32{
		arkv1.ActionType_ACTION_TYPE_ENABLE_PLUGIN:        30,
		arkv1.ActionType_ACTION_TYPE_DISABLE_PLUGIN:       31,
		arkv1.ActionType_ACTION_TYPE_CONFIGURE_PLUGIN:     32,
		arkv1.ActionType_ACTION_TYPE_SYNC_DNS_DHCP:        33,
		arkv1.ActionType_ACTION_TYPE_CREATE_FAAS_FUNCTION: 34,
		arkv1.ActionType_ACTION_TYPE_UPDATE_FAAS_FUNCTION: 35,
		arkv1.ActionType_ACTION_TYPE_DELETE_FAAS_FUNCTION: 36,
		arkv1.ActionType_ACTION_TYPE_START_MIGRATION:      37,
		arkv1.ActionType_ACTION_TYPE_CUTOVER_MIGRATION:    38,
		arkv1.ActionType_ACTION_TYPE_ROLLBACK_MIGRATION:   39,
	}
	for action, wantNum := range wantActions {
		if int32(action) != wantNum {
			t.Fatalf("ActionType %s mismatch: got %d, want %d", action.String(), int32(action), wantNum)
		}
	}

	schemaPath := filepath.Clean(filepath.Join("..", "..", "..", "..", "schemas", "plugin-manifest.schema.json"))
	raw, err := os.ReadFile(schemaPath)
	if err != nil {
		t.Fatalf("read schema %s: %v", schemaPath, err)
	}
	var schema map[string]any
	if err := json.Unmarshal(raw, &schema); err != nil {
		t.Fatalf("parse schema: %v", err)
	}
	props := schema["properties"].(map[string]any)
	specProps := props["spec"].(map[string]any)["properties"].(map[string]any)
	if _, ok := specProps["secrets"]; !ok {
		t.Fatalf("expected secrets property in plugin-manifest.schema.json")
	}
	capEnumRaw := specProps["requiredCapabilities"].(map[string]any)["items"].(map[string]any)["enum"].([]any)
	capEnum := make([]string, 0, len(capEnumRaw))
	for _, v := range capEnumRaw {
		capEnum = append(capEnum, v.(string))
	}
	for _, req := range []string{"warm-migration", "cdi-upload"} {
		if !slices.Contains(capEnum, req) {
			t.Fatalf("expected capability %q in schema enum %v", req, capEnum)
		}
	}
}
