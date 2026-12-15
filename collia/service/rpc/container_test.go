package rpc

import (
	"context"
	"errors"
	"reflect"
	"testing"

	rpcSchema "common/rpc/schema"

	"github.com/amuluze/docker"
)

var errContainerMutation = errors.New("container mutation failed")

func TestImageImportRejectsEmptyData(t *testing.T) {
	err := (&Service{}).ImageImport(context.Background(), rpcSchema.ImageImportArgs{FileName: "image.tar"}, &rpcSchema.ImageImportReply{})
	if err == nil {
		t.Fatal("expected empty image data to be rejected")
	}
}

type fakeContainerMutationManager struct {
	containers []docker.ContainerSummary
	listErr    error
	createID   string
	createErr  error
	operations []string
	createArgs rpcSchema.ContainerUpdateArgs
}

func (f *fakeContainerMutationManager) ListContainer(context.Context) ([]docker.ContainerSummary, error) {
	if f.listErr != nil {
		return nil, f.listErr
	}
	return f.containers, nil
}

func (f *fakeContainerMutationManager) CreateContainer(_ context.Context, name, image, network string, ports, volumes, environments, commands []string, labels map[string]string) (string, error) {
	f.operations = append(f.operations, "create:"+name)
	f.createArgs = rpcSchema.ContainerUpdateArgs{
		Name: name, Image: image, Network: network, Ports: ports, Volumes: volumes,
		Environments: environments, Commands: commands, Labels: labels,
	}
	if f.createErr != nil {
		return "", f.createErr
	}
	return f.createID, nil
}

func (f *fakeContainerMutationManager) StartContainer(_ context.Context, id string) error {
	f.operations = append(f.operations, "start:"+id)
	return nil
}

func (f *fakeContainerMutationManager) StopContainer(_ context.Context, id string) error {
	f.operations = append(f.operations, "stop:"+id)
	return nil
}

func (f *fakeContainerMutationManager) RestartContainer(_ context.Context, id string) error {
	f.operations = append(f.operations, "restart:"+id)
	return nil
}

func (f *fakeContainerMutationManager) DeleteContainer(_ context.Context, id string) error {
	f.operations = append(f.operations, "delete:"+id)
	return nil
}

func (f *fakeContainerMutationManager) RenameContainer(_ context.Context, id, name string) error {
	f.operations = append(f.operations, "rename:"+id+":"+name)
	return nil
}

type fakeRestartPolicyUpdater struct {
	err        error
	operations *[]string
}

func (f *fakeRestartPolicyUpdater) UpdateRestartPolicy(_ context.Context, id, policy string) error {
	*f.operations = append(*f.operations, "policy:"+id+":"+policy)
	return f.err
}

func TestContainerUpdateRecreatesAndRestoresRunningState(t *testing.T) {
	manager := &fakeContainerMutationManager{
		containers: []docker.ContainerSummary{{ID: "old-id", Name: "old", State: "running"}},
		createID:   "new-id",
	}
	updater := &fakeRestartPolicyUpdater{operations: &manager.operations}
	args := rpcSchema.ContainerUpdateArgs{
		ContainerID: "old-id", Name: "new", Image: "nginx:latest", Network: "bridge",
		Ports: []string{"8080:80"}, RestartPolicy: "unless-stopped",
	}

	newID, err := recreateContainer(context.Background(), manager, updater, args)
	if err != nil {
		t.Fatalf("recreateContainer: %v", err)
	}
	if newID != "new-id" {
		t.Fatalf("new id = %q, want new-id", newID)
	}
	want := []string{
		"stop:old-id",
		"rename:old-id:old-beacon-backup",
		"create:new",
		"policy:new-id:unless-stopped",
		"start:new-id",
		"delete:old-id",
	}
	if !reflect.DeepEqual(manager.operations, want) {
		t.Fatalf("operations = %#v, want %#v", manager.operations, want)
	}
}

func TestContainerUpdateRollsBackWhenCreateFails(t *testing.T) {
	manager := &fakeContainerMutationManager{
		containers: []docker.ContainerSummary{{ID: "old-id", Name: "old", State: "running"}},
		createErr:  errContainerMutation,
	}
	updater := &fakeRestartPolicyUpdater{operations: &manager.operations}

	_, err := recreateContainer(context.Background(), manager, updater, rpcSchema.ContainerUpdateArgs{
		ContainerID: "old-id", Name: "new", Image: "nginx:latest", Network: "bridge",
	})
	if !errors.Is(err, errContainerMutation) {
		t.Fatalf("error = %v, want create error", err)
	}
	want := []string{
		"stop:old-id",
		"rename:old-id:old-beacon-backup",
		"create:new",
		"rename:old-id:old",
		"start:old-id",
	}
	if !reflect.DeepEqual(manager.operations, want) {
		t.Fatalf("operations = %#v, want %#v", manager.operations, want)
	}
}

func TestContainerUpdateRollsBackWhenRestartPolicyFails(t *testing.T) {
	manager := &fakeContainerMutationManager{
		containers: []docker.ContainerSummary{{ID: "old-id", Name: "old", State: "stopped"}},
		createID:   "new-id",
	}
	updater := &fakeRestartPolicyUpdater{err: errContainerMutation, operations: &manager.operations}

	_, err := recreateContainer(context.Background(), manager, updater, rpcSchema.ContainerUpdateArgs{
		ContainerID: "old-id", Name: "new", Image: "nginx:latest", Network: "bridge", RestartPolicy: "always",
	})
	if !errors.Is(err, errContainerMutation) {
		t.Fatalf("error = %v, want policy error", err)
	}
	want := []string{
		"rename:old-id:old-beacon-backup",
		"create:new",
		"policy:new-id:always",
		"delete:new-id",
		"rename:old-id:old",
	}
	if !reflect.DeepEqual(manager.operations, want) {
		t.Fatalf("operations = %#v, want %#v", manager.operations, want)
	}
}

func TestContainerUpdateRejectsUnknownContainer(t *testing.T) {
	manager := &fakeContainerMutationManager{}
	updater := &fakeRestartPolicyUpdater{operations: &manager.operations}

	_, err := recreateContainer(context.Background(), manager, updater, rpcSchema.ContainerUpdateArgs{ContainerID: "missing"})
	if err == nil {
		t.Fatal("expected missing container error")
	}
	if len(manager.operations) != 0 {
		t.Fatalf("unexpected operations: %#v", manager.operations)
	}
}

func TestContainerUpdatePreservesOmittedRuntimeConfiguration(t *testing.T) {
	old := docker.ContainerSummary{
		ID:           "old-id",
		Name:         "old",
		Image:        "old:image",
		Network:      "old-network",
		State:        "stopped",
		Ports:        []string{"8080:80"},
		Volumes:      []string{"/data:/app/data"},
		Environments: []string{"TZ=Asia/Shanghai"},
		Commands:     []string{"./server", "--listen", ":8080"},
		Labels:       map[string]string{"owner": "platform"},
	}
	manager := &fakeContainerMutationManager{
		containers: []docker.ContainerSummary{old},
		createID:   "new-id",
	}
	updater := &fakeRestartPolicyUpdater{operations: &manager.operations}

	_, err := recreateContainer(context.Background(), manager, updater, rpcSchema.ContainerUpdateArgs{
		ContainerID: "old-id",
		Name:        "renamed",
	})
	if err != nil {
		t.Fatalf("recreateContainer: %v", err)
	}
	if !reflect.DeepEqual(manager.createArgs.Ports, old.Ports) {
		t.Fatalf("ports = %#v, want %#v", manager.createArgs.Ports, old.Ports)
	}
	if !reflect.DeepEqual(manager.createArgs.Volumes, old.Volumes) {
		t.Fatalf("volumes = %#v, want %#v", manager.createArgs.Volumes, old.Volumes)
	}
	if !reflect.DeepEqual(manager.createArgs.Environments, old.Environments) {
		t.Fatalf("environments = %#v, want %#v", manager.createArgs.Environments, old.Environments)
	}
	if !reflect.DeepEqual(manager.createArgs.Commands, old.Commands) {
		t.Fatalf("commands = %#v, want %#v", manager.createArgs.Commands, old.Commands)
	}
	if !reflect.DeepEqual(manager.createArgs.Labels, old.Labels) {
		t.Fatalf("labels = %#v, want %#v", manager.createArgs.Labels, old.Labels)
	}
}

type containerMutationCase struct {
	name string
	run  func(*fakeContainerMutationManager) error
}

// containerMutationCases 覆盖 Agent 的五类容器变更入口，
// 复用生产代码中的保护检查与变更派发路径。
func containerMutationCases() []containerMutationCase {
	ctx := context.Background()
	return []containerMutationCase{
		{"update", func(m *fakeContainerMutationManager) error {
			updater := &fakeRestartPolicyUpdater{operations: &m.operations}
			_, err := recreateContainer(ctx, m, updater, rpcSchema.ContainerUpdateArgs{
				ContainerID: "cid", Name: "new", Image: "nginx:latest", Network: "bridge",
			})
			return err
		}},
		{"start", func(m *fakeContainerMutationManager) error { return startContainer(ctx, m, "cid") }},
		{"stop", func(m *fakeContainerMutationManager) error { return stopContainer(ctx, m, "cid") }},
		{"restart", func(m *fakeContainerMutationManager) error { return restartContainer(ctx, m, "cid") }},
		{"delete", func(m *fakeContainerMutationManager) error { return deleteContainer(ctx, m, "cid") }},
	}
}

// TestContainerMutationsRejectProtectedContainer 验证五类变更在派发前按运行时
// 实际容器名（trim + lower-case）拒绝系统保留容器，且不产生任何变更。
func TestContainerMutationsRejectProtectedContainer(t *testing.T) {
	for _, protectedName := range []string{"beacon", "Beacon", " beacon "} {
		for _, op := range containerMutationCases() {
			t.Run(protectedName+"/"+op.name, func(t *testing.T) {
				manager := &fakeContainerMutationManager{
					containers: []docker.ContainerSummary{{ID: "cid", Name: protectedName, State: "running"}},
					createID:   "new-cid",
				}

				err := op.run(manager)

				if !errors.Is(err, errProtectedContainer) {
					t.Fatalf("error = %v, want protected container rejection", err)
				}
				if len(manager.operations) != 0 {
					t.Fatalf("protected container must not be mutated, operations = %#v", manager.operations)
				}
			})
		}
	}
}

// TestContainerMutationsAllowOrdinaryContainer 验证普通容器五类变更仍照常派发。
func TestContainerMutationsAllowOrdinaryContainer(t *testing.T) {
	wantOperations := map[string][]string{
		"update":  {"stop:cid", "rename:cid:nginx-beacon-backup", "create:new", "policy:new-cid:always", "start:new-cid", "delete:cid"},
		"start":   {"start:cid"},
		"stop":    {"stop:cid"},
		"restart": {"restart:cid"},
		"delete":  {"delete:cid"},
	}
	for _, op := range containerMutationCases() {
		t.Run(op.name, func(t *testing.T) {
			manager := &fakeContainerMutationManager{
				containers: []docker.ContainerSummary{{ID: "cid", Name: "nginx", State: "running"}},
				createID:   "new-cid",
			}

			if err := op.run(manager); err != nil {
				t.Fatalf("%s: %v", op.name, err)
			}
			if !reflect.DeepEqual(manager.operations, wantOperations[op.name]) {
				t.Fatalf("operations = %#v, want %#v", manager.operations, wantOperations[op.name])
			}
		})
	}
}

// TestContainerMutationsFailClosedWhenRuntimeUnavailable 验证无法从运行时确认
// 容器名称（列表失败或查找失败）时五类变更全部拒绝且不下发。
func TestContainerMutationsFailClosedWhenRuntimeUnavailable(t *testing.T) {
	for _, op := range containerMutationCases() {
		t.Run(op.name+"/list_error", func(t *testing.T) {
			manager := &fakeContainerMutationManager{listErr: errContainerMutation, createID: "new-cid"}

			err := op.run(manager)

			if !errors.Is(err, errContainerMutation) {
				t.Fatalf("error = %v, want list failure", err)
			}
			if len(manager.operations) != 0 {
				t.Fatalf("operations = %#v, want none", manager.operations)
			}
		})
		t.Run(op.name+"/not_found", func(t *testing.T) {
			manager := &fakeContainerMutationManager{createID: "new-cid"}

			err := op.run(manager)

			if err == nil {
				t.Fatal("expected unknown container to be rejected")
			}
			if len(manager.operations) != 0 {
				t.Fatalf("operations = %#v, want none", manager.operations)
			}
		})
	}
}

type fakeDockerConflict struct{ error }

// Conflict 满足 docker errdefs 的冲突错误标记接口。
func (fakeDockerConflict) Conflict() {}

// TestContainerCreateErrorMapsNameConflict 名称冲突必须归一为可定位文案，
// 与历史本地记录守卫的错误语义一致（Docker 是容器名唯一性的唯一事实源）。
func TestContainerCreateErrorMapsNameConflict(t *testing.T) {
	mapped := containerCreateError("web-1", fakeDockerConflict{errContainerMutation})
	if mapped == nil || mapped.Error() != "container web-1 already exists" {
		t.Fatalf("name conflict must map to historical error text, got %v", mapped)
	}
	if err := containerCreateError("web-1", errContainerMutation); err != errContainerMutation {
		t.Fatalf("non-conflict error must pass through unchanged, got %v", err)
	}
	if err := containerCreateError("web-1", nil); err != nil {
		t.Fatalf("nil error must stay nil, got %v", err)
	}
}
